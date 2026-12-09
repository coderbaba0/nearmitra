// Shared deterministic labels/values for the decoded camera fixture, gateway
// fixture and Replay Lab. These are synthetic fixture labels, not recognition.
(function (root, factory) {
  const data = factory();
  if (typeof module === 'object' && module.exports) module.exports = data;
  else root.NearMitraPilotReplayInputs = data;
})(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  return {
    scale: { zero_kg: 0, positive_kg: 12.75 },
    camera: { expected_eligible_crossings: 3, crossings: [
      { id: 'forward-1', at_ms: 1000, direction: 'right', eligible: true },
      { id: 'reverse', at_ms: 2000, direction: 'left', eligible: false },
      { id: 'pause-2', at_ms: 3000, direction: 'right', eligible: true },
      { id: 'linger-3', at_ms: 4000, direction: 'right', eligible: true }
    ] }
  };
});
