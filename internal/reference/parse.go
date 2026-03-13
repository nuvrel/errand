package reference

import "github.com/hashicorp/hcl/v2"

// FromExpr extracts all references from the variables in an HCL expression.
// Traversals that cannot be resolved into a known reference kind are reported
// as diagnostics and excluded from the result.
func FromExpr(expr hcl.Expression) ([]Ref, hcl.Diagnostics) {
	var (
		refs  []Ref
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

// FromTraversal resolves an HCL traversal into a Ref. The traversal must have
// the form <kind>.<name>, where kind is one of "var", "computed", or "task".
func FromTraversal(t hcl.Traversal) (Ref, hcl.Diagnostics) {
	if len(t) < 2 {
		return Ref{}, hcl.Diagnostics{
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
		return Ref{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Invalid reference name",
				Detail:   "Reference name must be a valid identifier.",
				Subject:  t[1].SourceRange().Ptr(),
			},
		}
	}

	root := t.RootName()

	switch root {
	case "var":
		return Ref{Kind: KindVariable, Name: attr.Name}, nil
	case "computed":
		return Ref{Kind: KindComputed, Name: attr.Name}, nil
	case "task":
		return Ref{Kind: KindTask, Name: attr.Name}, nil
	default:
		return Ref{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Invalid reference type",
				Detail:   "Reference type must be 'var', 'computed', or 'task'.",
				Subject:  t[0].SourceRange().Ptr(),
			},
		}
	}
}
