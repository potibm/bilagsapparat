package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/potibm/bilagsapparat/internal/app/einvoice"
)

// dictionaryPreview limits how much of a PDF stream dictionary the inspection prints.
const dictionaryPreview = 120

func NewEInvoiceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "einvoice",
		Short: "Electronic invoices (XRechnung, ZUGFeRD / Factur-X)",
	}
}

func NewEInvoiceInspectCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect <file>",
		Short: "Show what the app reads from an e-invoice (PDF or XML), or why it finds none",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runEInvoiceInspect(cmd, args[0])
		},
	}
}

func runEInvoiceInspect(cmd *cobra.Command, path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	out := cmd.OutOrStdout()

	invoice, parseErr := einvoice.Parse(content)
	if parseErr == nil {
		encoded, err := json.MarshalIndent(invoice, "", "  ")
		if err != nil {
			return fmt.Errorf("encoding invoice: %w", err)
		}

		_, _ = fmt.Fprintln(out, string(encoded))

		return nil
	}

	_, _ = fmt.Fprintf(out, "no e-invoice found: %v\n", parseErr)

	if len(content) < len("%PDF") || string(content[:4]) != "%PDF" {
		return nil
	}

	_, _ = fmt.Fprintln(out, "streams in the PDF:")

	for _, stream := range einvoice.PDFStreams(content) {
		dict := stream.Dictionary
		if len(dict) > dictionaryPreview {
			dict = dict[:dictionaryPreview] + "…"
		}

		status := stream.Root
		if stream.Skipped != "" {
			status = "skipped: " + stream.Skipped
		} else if status == "" {
			status = "no XML"
		}

		_, _ = fmt.Fprintf(out, "  @%d  %s  [%s]\n", stream.Offset, status, dict)
	}

	return nil
}
