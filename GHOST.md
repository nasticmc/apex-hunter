# Live ghost comparison

Choose a saved lap from the same car and layout as your current drive. This adds a second timing comparison alongside your own reference. The ghost never seeds personal records, braking physics, fuel consumption or the driver profile. An imported lap can therefore serve as a practice target without replacing your best.

- **Time delta** compares elapsed seconds at your current track distance. Positive means you are behind.
- **Speed delta** is your speed minus the ghost's speed at that distance, in km/h.
- **Distance delta** compares both spline positions at equal elapsed time. Positive means you are ahead. After the ghost finishes, the calculation holds its last recorded position.
- **Zone loss** compares time through the latest complete ghost braking zone. Positive means you took longer. Ghost zone numbers follow that lap's own brake inputs and may differ from your personal reference.
- **Brake offset** measures your brake application relative to the ghost's. Positive means later. **Exit delta** measures your speed minus the ghost's at the end of that zone.

Changing targets midway through a lap skips previously completed zones. Invalid laps suspend timing until a clean start. A car or layout change clears the target. Timing still works without position or tyre data. Without a distinct braking event, only the running comparison is available.

A lost 0.15 seconds or more can trigger a short call after a zone. Calls yield to spotter alerts and recent engineer messages, expire after six seconds and stay quiet during heavy cornering, braking, Quiet and Race modes. In Corner mode the selected zone number is used.

Use the information to compare techniques in practice. Differences in conditions, assists, fuel or setup can make an imported target unsuitable.
