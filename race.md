# Race engineer and spotter

## Race setup

Extract the plugin ZIP into your Assetto Corsa folder. In Assetto Corsa enable **Apex Hunter**. In the dashboard select Race mode for fewer corner reviews or Endurance for fuel coaching. Enable one voice output to hear the calls.

The Python app samples car centres, player front tyre contact points and lap progress about ten times per second. It updates a local snapshot at `%APPDATA%\ApexCoach\traffic-<game PID>.txt`. Drivers' names are not collected. Missing game calls, invalid packets, pit mode, speed below 8 km/h or a feed older than half a second suppress spotter calls. Check the AC Python log for opponent feed errors.

- The side estimate uses the front axle's direction and a fixed overlap window. It suppresses large height differences and briefly delays clear calls. Car widths, collisions, lag, multilevel tracks and packet loss can affect warnings. Check mirrors and radar before changing line.
- Ahead and behind refer to the nearest cars in either direction around the circuit, including lapped cars. The numbers correspond to AC car slots. Time intervals use your reference lap or current speed. Closing speed and catch time extrapolate roughly four to eight seconds of uninterrupted distance changes. Catch estimates require more than 0.5 m/s closing speed and a horizon of at most five minutes. These estimates can vary sharply around corners.

## Strategy

- A lap-count race reserves one lap's worth of fuel. Small shortfalls trigger a suggested lift before your usual marker. This is an experiment. Confirm actual fuel burn and account for tank capacity, mandatory pit rules and safety laps.
- Pace compares the last two and first two clean laps within a rolling set of up to six laps on this stint. A pit visit or compound change starts a new stint. A slower pace and declining wear signal suggest possible degradation. Other causes include traffic, damage, weather and mistakes. The wear channel is shown in game units, with zero treated as missing.
- The one-lap undercut scenario assumes fresh tyres immediately recover early pace and equal pit losses. The overcut scenario assumes a slower early baseline. These simple scenarios omit actual rival pit plans, cold tyre penalties, traffic and service time. A positive gap-adjusted estimate means the hypothetical gain exceeds the current gap.
- Damage uses the strongest of AC's four raw body impact channels. A change is a prompt to check the car. It does not quantify repair time or loss of performance.

## Reading the live race estimates

| Pit wall row | How to use it |
| --- | --- |
| Pit window estimate | L3–6 means a stop at the end of any lap from 3 to 6. The earliest stop leaves a final stint that fits a full tank. The latest keeps a one-lap reserve at the current burn rate. A projected 1% pace drop may bring the review forward. |
| Tyre pace estimate | A short forecast of when your pace could be 1% slower than the baseline. Check pressures, traffic and handling before blaming the tyres. |
| Lift trial | The zone, target distance from the start line and metres before your normal brake marker. Lift the throttle, keep the same braking marker and check fuel burn on the next lap. |
| Repeated gain | Where you closed on the same car in two successive laps. Plan the exit and look for space. A gap trend cannot predict a safe pass. |
| Rear pressure | A car within 80 m is closing at least 2 m/s with a projected catch in six seconds or less. Check your mirrors and hold a predictable line. |

**Fuel.** The window assumes refuelling is available, a known tank size and lap count, and a one-lap reserve at the finish. An early tyre review outside the single-stop fuel window is flagged separately. Check pit rules, service time, rival gaps and fuel multipliers. No measured pit loss or rival fuel data enters this estimate.

The lift trial checks for at least 80% reference throttle, little braking and low lateral acceleration on the approach to a marker reached at 130 km/h or faster. A 1–8% saving target gives a trial lead of roughly 25–60 m. A larger shortfall calls for fuel planning. Endurance practice can use a 5% trial target without a race distance. These are starting points for an experiment. Fuel cut and drag vary by car.

**Tyres.** The model needs four to six consecutive clean laps, four valid wear channels and a declining mean wear signal. It fits a pace trend between the first and last two laps in that window and checks for outliers. It only estimates up to six laps ahead. A pit visit or compound change resets the sample. The 1% threshold describes pace and says nothing about physical tyre failure.

**Traffic and radio.** Repeated gains compare estimated reference-time gaps at zone entry and exit. Both laps need at least 0.10 s gained on the same car slot within five seconds ahead. A broken feed, a change of opponent or a side-by-side overlap cancels the measurement in progress. Estimates can still be affected by a rival's mistake, a lapped car or a driver change.

Race and Endurance modes can announce the closing car, fuel trial, repeated gain and possible tyre fade on a quiet approach. These extra calls are spaced at least 20 seconds apart and pause for flags, spotter overlap, invalid laps and pit visits. Quiet radio suppresses them. The compact HUD hint remains visual.
