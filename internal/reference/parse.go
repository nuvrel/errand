package reference

import "github.com/hashicorp/hcl/v2"

// FromExpr extracts all references from the variables in an
// [hcl.Expression].
// Traversals that cannot be resolved into a known reference kind are
// reported as [hcl.Diagnostic] and excluded from the result.
func FromExpr(expr hcl.Expression) ([]Located, hcl.Diagnostics) {
	var (
		refs  []Located
		diags hcl.Diagnostics
	)

	for _, t := range expr.Variables() {
		ref, d := FromTraversal(t)
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}

		refs = append(refs, ref)
	}

	return refs, diags
}

// FromTraversal resolves an [hcl.Traversal] into a [Located] reference.
// The traversal must have the form <kind>.<name>, where kind is one of
// "var", "computed", or "task".
// The returned [Located] carries the traversal's source range.
func FromTraversal(t hcl.Traversal) (Located, hcl.Diagnostics) {
	if len(t) < 2 { //nolint:mnd
		return Located{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Invalid reference",
				Detail:   "References must be written as 'type.name'.",
				Subject:  t.SourceRange().Ptr(),
			},
		}
	}

	attr, ok := t[1].(hcl.TraverseAttr)
	if !ok {
		return Located{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Invalid reference name",
				Detail:   "Reference name must be a valid identifier.",
				Subject:  t[1].SourceRange().Ptr(),
			},
		}
	}

	switch t.RootName() {
	case "var":
		return Located{Ref: Ref{Kind: KindVariable, Name: attr.Name}, Range: t.SourceRange()}, nil
	case "computed":
		return Located{Ref: Ref{Kind: KindComputed, Name: attr.Name}, Range: t.SourceRange()}, nil
	case "task":
		return Located{Ref: Ref{Kind: KindTask, Name: attr.Name}, Range: t.SourceRange()}, nil
	default:
		return Located{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Invalid reference type",
				Detail:   "Reference type must be 'var', 'computed', or 'task'.",
				Subject:  t[0].SourceRange().Ptr(),
			},
		}
	}
}
