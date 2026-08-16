package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/DimitryusX/hozon/hozon-cli/internal/archive"
	"github.com/DimitryusX/hozon/hozon-cli/internal/client"
	"github.com/DimitryusX/hozon/hozon-cli/internal/completion"
	"github.com/DimitryusX/hozon/hozon-cli/internal/config"
	"github.com/DimitryusX/hozon/hozon-cli/internal/ignore"
	"github.com/DimitryusX/hozon/hozon-cli/internal/progress"
	"github.com/DimitryusX/hozon/hozon-cli/internal/validation"
	"github.com/DimitryusX/hozon/hozon-cli/internal/version"
)

func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "hozon",
		Short:         "Create and restore independent directory snapshots",
		Version:       version.Detail(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetVersionTemplate("{{.Version}}\n")
	root.AddCommand(
		newVersionCmd(),
		newServerCmd(),
		newRegisterCmd(),
		newLoginCmd(),
		newLogoutCmd(),
		newPushCmd(),
		newListCmd(),
		newInfoCmd(),
		newPullCmd(),
		newDeleteCmd(),
	)
	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print CLI version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(version.Detail())
		},
	}
}

func withSignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func prompt(r io.Reader, w io.Writer, label string) (string, error) {
	fmt.Fprint(w, label+" ")
	sc := bufio.NewScanner(r)
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(sc.Text()), nil
}

func promptPassword(r io.Reader, w io.Writer, label string) (string, error) {
	// For MVP, read from stdin as plain text (works for scripts/tests).
	return prompt(r, w, label)
}

func mustClient() (*client.Client, error) {
	cfg, err := config.LoadCLI()
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("not configured; run `hozon server <url>` then `hozon login` or `hozon register`")
		}
		return nil, err
	}
	if cfg.ServerURL == "" {
		return nil, fmt.Errorf("server URL not set; run `hozon server <url>`")
	}
	if cfg.Token == "" {
		return nil, fmt.Errorf("not logged in; run `hozon login` or `hozon register`")
	}
	return client.New(cfg.ServerURL, cfg.Token), nil
}

func resolveServerURL() (string, error) {
	cfg, err := config.LoadOrEmpty()
	if err != nil {
		return "", err
	}
	if cfg.ServerURL != "" {
		return cfg.ServerURL, nil
	}
	raw, err := prompt(os.Stdin, os.Stdout, "Server URL:")
	if err != nil {
		return "", err
	}
	return config.NormalizeServerURL(raw)
}

func newServerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server [url]",
		Short: "Show or set the Hozon server URL",
		Long: `Show or set the default server URL stored in the local config.

Examples:
  hozon server
  hozon server https://hozon.cloud
  hozon server http://localhost:8080

The URL is saved in the OS config directory and reused by register, login, push, and other commands.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				cfg, err := config.LoadOrEmpty()
				if err != nil {
					return err
				}
				if cfg.ServerURL == "" {
					fmt.Println("Server URL is not set.")
					fmt.Println("Set it with: hozon server https://hozon.cloud")
					path, _ := config.ConfigPath()
					if path != "" {
						fmt.Printf("Config file: %s\n", path)
					}
					return nil
				}
				fmt.Println(cfg.ServerURL)
				return nil
			}
			if err := config.SetServerURL(args[0]); err != nil {
				return err
			}
			cfg, err := config.LoadCLI()
			if err != nil {
				return err
			}
			fmt.Printf("Server URL saved: %s\n", cfg.ServerURL)
			path, err := config.ConfigPath()
			if err == nil {
				fmt.Printf("Config file: %s\n", path)
			}
			return nil
		},
	}
	return cmd
}

func newRegisterCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "register",
		Short: "Register and store API token on this machine",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()

			serverURL, err := resolveServerURL()
			if err != nil {
				return err
			}
			name, err := prompt(os.Stdin, os.Stdout, "Name:")
			if err != nil {
				return err
			}
			password, err := promptPassword(os.Stdin, os.Stdout, "Password:")
			if err != nil {
				return err
			}
			confirm, err := promptPassword(os.Stdin, os.Stdout, "Confirm password:")
			if err != nil {
				return err
			}
			if password != confirm {
				return fmt.Errorf("passwords do not match")
			}
			name = validation.NormalizeUserName(name)
			if err := validation.ValidateUserName(name); err != nil {
				return err
			}
			if err := validation.ValidatePassword(password); err != nil {
				return err
			}
			c := client.New(serverURL, "")
			res, err := c.Register(ctx, name, password)
			if err != nil {
				return err
			}
			cfg, err := config.LoadOrEmpty()
			if err != nil {
				return err
			}
			cfg.ServerURL = serverURL
			cfg.Token = res.Token
			if err := config.SaveCLI(cfg); err != nil {
				return err
			}
			fmt.Println("Registered. API key saved - you won't need the password again on this machine.")
			return nil
		},
	}
}

func newLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Log in and store API token on this machine",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()

			serverURL, err := resolveServerURL()
			if err != nil {
				return err
			}
			name, err := prompt(os.Stdin, os.Stdout, "Name:")
			if err != nil {
				return err
			}
			password, err := promptPassword(os.Stdin, os.Stdout, "Password:")
			if err != nil {
				return err
			}
			name = validation.NormalizeUserName(name)
			if err := validation.ValidateUserName(name); err != nil {
				return err
			}
			c := client.New(serverURL, "")
			token, err := c.Login(ctx, name, password)
			if err != nil {
				return err
			}
			cfg, err := config.LoadOrEmpty()
			if err != nil {
				return err
			}
			cfg.ServerURL = serverURL
			cfg.Token = token
			if err := config.SaveCLI(cfg); err != nil {
				return err
			}
			fmt.Println("Logged in. API key saved - you won't need the password again on this machine.")
			return nil
		},
	}
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Log out and revoke local token",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()
			c, err := mustClient()
			if err == nil {
				_ = c.Logout(ctx)
			}
			if err := config.ClearToken(); err != nil {
				return err
			}
			fmt.Println("Logged out.")
			return nil
		},
	}
}

func newPushCmd() *cobra.Command {
	var nameFlag string
	cmd := &cobra.Command{
		Use:   "push [name]",
		Short: "Create a snapshot of the current directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()

			c, err := mustClient()
			if err != nil {
				return err
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			name := nameFlag
			if len(args) == 1 {
				if name != "" && name != args[0] {
					return fmt.Errorf("conflicting snapshot names: %q and --name %q", args[0], name)
				}
				name = args[0]
			}
			if name == "" {
				name = validation.GenerateSnapshotName(cwd)
			}
			if err := validation.ValidateSnapshotName(name); err != nil {
				return err
			}

			fmt.Printf("Snapshot: %s\n", name)
			fmt.Println("Scanning files...")
			matcher, err := ignore.Load(cwd)
			if err != nil {
				return err
			}
			scan, err := archive.Scan(cwd, matcher)
			if err != nil {
				return err
			}
			for _, s := range scan.SkippedSymlinks {
				fmt.Printf("Warning: skipping unsafe symlink %s\n", s)
			}
			fmt.Printf("Files: %d\n", scan.FilesCount)
			fmt.Printf("Original size: %s\n", formatSize(scan.OriginalSize))
			fmt.Println("Creating archive...")

			tmp, err := os.CreateTemp("", "hozon-*.tar.gz")
			if err != nil {
				return err
			}
			tmpPath := tmp.Name()
			_ = tmp.Close()
			defer os.Remove(tmpPath)

			if _, err := archive.Create(cwd, tmpPath, matcher); err != nil {
				return err
			}
			st, err := os.Stat(tmpPath)
			if err != nil {
				return err
			}
			fmt.Printf("Archive size: %s\n", formatSize(st.Size()))

			sum, err := archive.SHA256File(tmpPath)
			if err != nil {
				return err
			}
			fmt.Printf("SHA-256: %s\n", sum)
			fmt.Println("Uploading...")

			bar := progress.New("Upload", st.Size())
			_, err = c.UploadSnapshot(ctx, client.UploadMeta{
				Name:           name,
				SourceFolder:   filepath.Base(cwd),
				FilesCount:     scan.FilesCount,
				OriginalSize:   scan.OriginalSize,
				ChecksumSHA256: sum,
				ArchivePath:    tmpPath,
				Progress: func(r io.Reader, size int64) io.Reader {
					return bar.Reader(r)
				},
			})
			bar.Finish()
			if err != nil {
				return err
			}
			fmt.Println("Snapshot created successfully.")
			return nil
		},
	}
	cmd.Flags().StringVar(&nameFlag, "name", "", "Snapshot name (same as positional argument)")
	return cmd
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List snapshots",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()
			c, err := mustClient()
			if err != nil {
				return err
			}
			list, err := c.ListSnapshots(ctx)
			if err != nil {
				return err
			}
			tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "NAME\tSIZE\tFILES\tCREATED")
			for _, s := range list {
				created := s.CreatedAt
				if t, err := time.Parse(time.RFC3339, s.CreatedAt); err == nil {
					created = t.Local().Format("2006-01-02 15:04")
				}
				fmt.Fprintf(tw, "%s\t%s\t%d\t%s\n", s.Name, formatSize(s.ArchiveSize), s.FilesCount, created)
			}
			return tw.Flush()
		},
	}
}

func completeSnapshotNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	cfg, err := config.LoadOrEmpty()
	if err != nil || cfg.ServerURL == "" || cfg.Token == "" {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	names, err := completion.SnapshotNames(ctx, cfg, client.New(cfg.ServerURL, cfg.Token))
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func newInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "info <snapshot-name>",
		Short:             "Show snapshot details",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeSnapshotNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()
			c, err := mustClient()
			if err != nil {
				return err
			}
			s, err := c.GetSnapshot(ctx, args[0])
			if err != nil {
				return err
			}
			fmt.Printf("ID:             %s\n", s.ID)
			fmt.Printf("Name:           %s\n", s.Name)
			fmt.Printf("Source folder:  %s\n", s.SourceFolder)
			fmt.Printf("Files:          %d\n", s.FilesCount)
			fmt.Printf("Original size:  %s\n", formatSize(s.OriginalSize))
			fmt.Printf("Archive size:   %s\n", formatSize(s.ArchiveSize))
			fmt.Printf("SHA-256:        %s\n", s.ChecksumSHA256)
			fmt.Printf("Created:        %s\n", s.CreatedAt)
			return nil
		},
	}
}

func newPullCmd() *cobra.Command {
	var into string
	cmd := &cobra.Command{
		Use:               "pull <snapshot-name>",
		Short:             "Download and restore a snapshot",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeSnapshotNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()
			c, err := mustClient()
			if err != nil {
				return err
			}
			name := args[0]
			dest := into
			if dest == "" {
				dest = filepath.Join(".", name)
			}
			if err := ensureEmptyDir(dest); err != nil {
				return err
			}

			fmt.Printf("Snapshot: %s\n", name)
			fmt.Println("Downloading...")

			tmp, err := os.CreateTemp("", "hozon-pull-*.tar.gz")
			if err != nil {
				return err
			}
			tmpPath := tmp.Name()
			_ = tmp.Close()
			defer os.Remove(tmpPath)

			var bar *progress.Bar
			serverChecksum, size, err := c.DownloadSnapshot(ctx, name, tmpPath, func(r io.Reader, total int64) io.Reader {
				bar = progress.New("Download", total)
				return bar.Reader(r)
			})
			if bar != nil {
				bar.Finish()
			}
			if err != nil {
				return err
			}
			fmt.Printf("Downloaded: %s\n", formatSize(size))
			fmt.Println("Verifying SHA-256...")
			sum, err := archive.SHA256File(tmpPath)
			if err != nil {
				return err
			}
			meta, err := c.GetSnapshot(ctx, name)
			if err != nil {
				return err
			}
			expected := meta.ChecksumSHA256
			if serverChecksum != "" {
				expected = serverChecksum
			}
			if !strings.EqualFold(sum, expected) {
				return fmt.Errorf("checksum mismatch: got %s, expected %s", sum, expected)
			}
			fmt.Printf("Extracting into: %s\n", dest)
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			if err := archive.Extract(tmpPath, dest); err != nil {
				return err
			}
			fmt.Println("Snapshot restored successfully.")
			return nil
		},
	}
	cmd.Flags().StringVar(&into, "into", "", "Destination directory")
	return cmd
}

func newDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:               "delete <snapshot-name>",
		Aliases:           []string{"remove"},
		Short:             "Delete a snapshot",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeSnapshotNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withSignalContext()
			defer cancel()
			c, err := mustClient()
			if err != nil {
				return err
			}
			name := args[0]
			if !yes {
				fmt.Printf("Delete snapshot %q? [y/N]: ", name)
				sc := bufio.NewScanner(os.Stdin)
				if !sc.Scan() {
					if err := sc.Err(); err != nil {
						return err
					}
					return io.EOF
				}
				ans := strings.ToLower(strings.TrimSpace(sc.Text()))
				if ans != "y" && ans != "yes" {
					fmt.Println("Cancelled.")
					return nil
				}
			}
			if err := c.DeleteSnapshot(ctx, name); err != nil {
				return err
			}
			fmt.Println("Snapshot deleted.")
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Skip confirmation")
	return cmd
}

func ensureEmptyDir(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !st.IsDir() {
		return fmt.Errorf("destination exists and is not a directory: %s", path)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("destination directory is not empty: %s", path)
	}
	return nil
}

func formatSize(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.1f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// ExitCode maps errors to process exit codes.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		if apiErr.Status == 401 {
			return 2
		}
		return 1
	}
	return 1
}
