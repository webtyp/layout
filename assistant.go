package layout

import "webtyp.com/dom"

// Assistant is an optional in-browser AI assistant handed to the chassis already built
// (api-harness rule 9). layout never imports wllama, agent or assistantpanel: omitting this
// piece from the app's composition root leaves zero bytes of the assistant in the bundle.
type Assistant interface {
	// Trigger is the "✦ AI" button rendered beside "(i)" in the header; it hides itself when
	// the open screen exposes no tools (D5).
	Trigger() dom.Component
	// Panel is the non-modal side panel rendered beside the main stage (D5).
	Panel() dom.Component
	// BindOpenRecord connects the D14 result card's "View" button to open the record in its form.
	BindOpenRecord(open func(entity, recordID string))
}
