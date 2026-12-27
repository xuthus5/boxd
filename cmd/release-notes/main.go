package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xuthus5/boxd/internal/releasenotes"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "manifest":
		err = runManifest(os.Args[2:])
	case "render":
		err = runRender(os.Args[2:])
	case "mysums":
		err = runMyGoChecksums(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "release-notes:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: release-notes manifest --release-json FILE --assets DIR --out-dir DIR [options]")
	fmt.Fprintln(os.Stderr, "       release-notes render --release-json FILE --assets DIR --channel stable|nightly --out FILE [options]")
	fmt.Fprintln(os.Stderr, "       release-notes mysums --assets DIR --out FILE")
}

func runMyGoChecksums(args []string) error {
	flags := flag.NewFlagSet("mysums", flag.ContinueOnError)
	assetsDir := flags.String("assets", "", "directory containing the attached release assets")
	out := flags.String("out", "", "output SHA256SUMS path")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *assetsDir == "" || *out == "" {
		return fmt.Errorf("--assets and --out are required")
	}
	return releasenotes.WriteMyGoChecksums(*out, *assetsDir)
}

func runManifest(args []string) error {
	flags := flag.NewFlagSet("manifest", flag.ContinueOnError)
	releasePath := flags.String("release-json", "", "GitHub release JSON")
	assetsDir := flags.String("assets", "", "directory containing the attached release assets")
	outDir := flags.String("out-dir", "", "directory for boxd-manifest.json and checksums.txt")
	repository := flags.String("repository", os.Getenv("GITHUB_REPOSITORY"), "GitHub repository")
	version := flags.String("version", "", "release version; defaults to the release tag")
	commit := flags.String("commit", os.Getenv("GITHUB_SHA"), "source commit")
	channel := flags.String("channel", "stable", "stable or nightly")
	published := flags.String("published-at", "", "release timestamp")
	image := flags.String("container-image", "", "container image without tag")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *releasePath == "" || *assetsDir == "" || *outDir == "" {
		return fmt.Errorf("--release-json, --assets and --out-dir are required")
	}
	release, err := releasenotes.LoadRelease(*releasePath)
	if err != nil {
		return err
	}
	assets, err := releasenotes.BuildCatalog(release, *assetsDir)
	if err != nil {
		return err
	}
	if err := releasenotes.ValidateCatalog(assets); err != nil {
		return err
	}
	if err := releasenotes.ValidateRequired(assets, *channel); err != nil {
		return err
	}
	if *version == "" {
		*version = release.EffectiveTag()
	}
	if *published == "" {
		*published = release.EffectivePublishedAt()
	}
	if *published == "" {
		*published = time.Now().UTC().Format(time.RFC3339)
	}
	if *image == "" && *repository != "" {
		*image = "ghcr.io/" + strings.ToLower(*repository)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return err
	}
	manifestPath := filepath.Join(*outDir, "boxd-manifest.json")
	if err := releasenotes.WriteManifest(manifestPath, assets, releasenotes.ManifestOptions{
		Repository: *repository,
		Version:    *version,
		ReleaseTag: release.EffectiveTag(),
		Commit:     *commit,
		Channel:    *channel,
		Published:  *published,
		Image:      *image,
		Prerelease: release.EffectivePrerelease(),
	}); err != nil {
		return err
	}
	return releasenotes.WriteChecksums(filepath.Join(*outDir, "checksums.txt"), *assetsDir, assets, manifestPath)
}

func runRender(args []string) error {
	flags := flag.NewFlagSet("render", flag.ContinueOnError)
	releasePath := flags.String("release-json", "", "GitHub release JSON")
	assetsDir := flags.String("assets", "", "directory containing the attached release assets")
	repository := flags.String("repository", os.Getenv("GITHUB_REPOSITORY"), "GitHub repository")
	version := flags.String("version", "", "release version; defaults to the release tag")
	commit := flags.String("commit", os.Getenv("GITHUB_SHA"), "source commit")
	channel := flags.String("channel", "stable", "stable or nightly")
	published := flags.String("published-at", "", "release timestamp")
	image := flags.String("container-image", "", "container image without tag")
	out := flags.String("out", "-", "output Markdown path, or - for stdout")
	verifyURLs := flags.Bool("verify-urls", false, "verify every asset is downloadable before publishing")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *releasePath == "" || *assetsDir == "" {
		return fmt.Errorf("--release-json and --assets are required")
	}
	release, err := releasenotes.LoadRelease(*releasePath)
	if err != nil {
		return err
	}
	assets, err := releasenotes.BuildCatalog(release, *assetsDir)
	if err != nil {
		return err
	}
	if err := releasenotes.ValidateCatalog(assets); err != nil {
		return err
	}
	if *verifyURLs {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		token := os.Getenv("GH_TOKEN")
		if token == "" {
			token = os.Getenv("GITHUB_TOKEN")
		}
		if err := releasenotes.VerifyURLs(ctx, assets, token, release.EffectiveDraft()); err != nil {
			return err
		}
	}
	if *version == "" {
		*version = release.EffectiveTag()
	}
	if *published == "" {
		*published = release.EffectivePublishedAt()
	}
	if *image == "" && *repository != "" {
		*image = "ghcr.io/" + strings.ToLower(*repository)
	}
	note, err := releasenotes.Render(release, assets, releasenotes.RenderOptions{
		Version:    *version,
		Repository: *repository,
		Channel:    *channel,
		Commit:     *commit,
		Image:      *image,
		Published:  *published,
	})
	if err != nil {
		return err
	}
	if *out == "-" {
		_, err = fmt.Print(note)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(*out, []byte(note), 0o644)
}
