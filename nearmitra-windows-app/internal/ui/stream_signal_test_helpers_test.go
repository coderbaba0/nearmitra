package ui

import "encoding/json"

// Observe retained records without consuming any production cursor. Existing
// R02/audit assertions still verify the same payload, route and suppression.
func savedStreamSignals(hs *HTTPServer) []StreamSignalEvent {
	j := hs.streamSignalsJournal()
	j.mu.Lock()
	defer j.mu.Unlock()
	var events []StreamSignalEvent
	for _, record := range j.records {
		var event StreamSignalEvent
		if json.Unmarshal(record.data, &event) == nil {
			events = append(events, event)
		}
	}
	return events
}
