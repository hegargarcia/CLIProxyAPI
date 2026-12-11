//go:build !unix

package cmd

import "context"

func watchCatalogReload(context.Context) {}
