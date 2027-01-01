package read

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// NewCommand is the driving adapter of gabo read: it opens one planning document, or ends its pages.
func NewCommand(uc UseCase) *cobra.Command {
	var chat, closePages, approve bool
	var translations []string
	var closeAfter string
	cmd := &cobra.Command{
		Use:   "read <document>",
		Short: "Open a planning document to read it in the browser, in the chat or as a link",
		Long: "Open one document of an intent folder: intent.md, spec.md, plan.md or proof.md.\n" +
			"The place comes from reading.place in the user's file. The page listens on this machine only\n" +
			"and closes after 12 hours or when the document is closed with --close.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			doc := args[0]
			out := cmd.OutOrStdout()
			if approve {
				if chat || closePages || len(translations) > 0 || cmd.Flags().Changed("close-after") {
					return fmt.Errorf("--approve takes no other flag")
				}
				a, err := uc.ApproveChat(ctx, doc)
				if err != nil {
					return approveRefusal(doc, err)
				}
				names := make([]string, 0, len(a.Files))
				for _, f := range a.Files {
					names = append(names, f.Path)
				}
				fmt.Fprintf(out, "approved %s as %s on %s, channel %s\n", strings.Join(names, ", "), a.Name, a.Date, a.Channel)
				return nil
			}
			if closePages {
				if chat || len(translations) > 0 || cmd.Flags().Changed("close-after") {
					return fmt.Errorf("--close takes no other flag")
				}
				n, err := uc.Close(ctx, doc)
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "closed %d page(s) of %s\n", n, doc)
				return nil
			}
			if chat && (len(translations) > 0 || cmd.Flags().Changed("close-after")) {
				return fmt.Errorf("--chat serves no page: --translation and --close-after do not apply")
			}
			req := Request{Document: doc, Chat: chat}
			for _, v := range translations {
				tf, err := parseTranslation(v)
				if err != nil {
					return err
				}
				req.Translations = append(req.Translations, tf)
			}
			if cmd.Flags().Changed("close-after") {
				d, err := time.ParseDuration(closeAfter)
				if err != nil || d <= 0 {
					return fmt.Errorf("--close-after: %q is not a positive duration", closeAfter)
				}
				req.CloseAfter = d
			}
			opened, err := uc.Open(ctx, req)
			if err != nil {
				return err
			}
			for _, note := range opened.Notes {
				fmt.Fprintln(cmd.ErrOrStderr(), "note: "+note)
			}
			if opened.Server == nil {
				fmt.Fprint(out, opened.Chat)
				return nil
			}
			defer opened.Server.Close()
			fmt.Fprintf(out, "link: %s\n", opened.Link)
			stop, cancel := signal.NotifyContext(ctx, os.Interrupt)
			defer cancel()
			select {
			case <-opened.Server.Done():
			case <-stop.Done():
			}
			fmt.Fprintln(out, "page closed")
			return nil
		},
	}
	cmd.Flags().BoolVar(&chat, "chat", false, "give the document to the chat: no page is served")
	cmd.Flags().StringArrayVar(&translations, "translation", nil, "offer a translation of the open version: <language>=<file>, repeatable")
	cmd.Flags().StringVar(&closeAfter, "close-after", "", "close the page after this duration, at most 12 hours (for example 30m)")
	cmd.Flags().BoolVar(&closePages, "close", false, "end the live pages of this document and delete their translated copies")
	cmd.Flags().BoolVar(&approve, "approve", false, "chat answer: write the approval of this document, with the channel chat, while it is open")
	return cmd
}

// approveRefusal says why a chat approval was not written and what the person does next (intent 0049 S18).
func approveRefusal(doc string, err error) error {
	proof := filepath.Join(filepath.Dir(doc), "proof.md")
	switch {
	case errors.Is(err, ErrProofNotOpen):
		return fmt.Errorf("not approved: the proof document is not open in the chat. Open it too: gabo read %s --chat", proof)
	case errors.Is(err, ErrProofChanged):
		return fmt.Errorf("not approved: the proof document changed after you opened it. Open it again: gabo read %s --chat", proof)
	case errors.Is(err, ErrChanged):
		return fmt.Errorf("not approved: the document changed after you opened it. Open it again: gabo read %s --chat", doc)
	case errors.Is(err, ErrNotOpen):
		return fmt.Errorf("not approved: the document is not open in the chat. Open it first: gabo read %s --chat", doc)
	case errors.Is(err, ErrNotWaiting):
		return fmt.Errorf("nothing to approve: %s does not wait for approval", doc)
	}
	return err
}

func parseTranslation(v string) (TranslationFile, error) {
	tag, path, ok := strings.Cut(v, "=")
	tag, path = strings.TrimSpace(tag), strings.TrimSpace(path)
	if !ok || tag == "" || path == "" {
		return TranslationFile{}, fmt.Errorf("--translation %q: want <language>=<file>", v)
	}
	return TranslationFile{Tag: tag, Path: path}, nil
}
