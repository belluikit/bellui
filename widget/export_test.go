package widget

// InitRichEntry gives e, a RichEntry that another widget embeds, the empty document
// NewRichEntry makes.
func InitRichEntry(e *RichEntry) { e.doc = newRichEntryDoc() }
