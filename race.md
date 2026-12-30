# Race engineer and spotter

## Race setup

Install the full Python app and its matching Windows engine. In Assetto Corsa enable **Apex Hunter**. In the dashboard select Race mode for fewer corner reviews or Endurance for fuel coaching. Enable one voice output to hear the calls. Run Demo for simulated traffic. Standalone live operation has no opponent feed.

The Python app samples car centres, player front tyre contact points and lap progress about ten times per second. It updates a local snapshot at `%APPDATA%\ApexCoach\traffic-<game PID>.txt`. Drivers' names are not collected. Missing game calls, invalid packets, pit mode, speed below 8 km/h or a feed older than half a second suppress spotter calls. Check the AC Python log for opponent feed errors.

- The side estimate uses the front axle's direction and a fixed overlap window. It suppresses large height differences and briefly delays clear calls. Car widths, collisions, lag, multilevel tracks and packet loss can affect warnings. Check mirrors and radar before changing line.
- Ahead and behind refer to the nearest cars in either direction around the circuit, including lapped cars. The numbers correspond to AC car slots. Time intervals use your reference lap or current speed. Closing speed and catch time extrapolate roughly four to eight seconds of uninterrupted distance changes. Catch estimates require more than 0.5 m/s closing speed and a horizon of at most five minutes. These estimates can vary sharply around corners.

## Strategy

- A lap-count race reserves one lap's worth of fuel. Small shortfalls trigger a suggested lift before your usual marker. This is an experiment. Confirm actual fuel burn and account for tank capacity, mandatory pit rules and safety laps.
- Pace compares the last two and first two clean laps within a rolling set of up to six laps on this stint. A pit visit or compound change starts a new stint. A slower pace and declining wear signal suggest possible degradation. Other causes include traffic, damage, weather and mistakes. The wear channel is shown in game units, with zero treated as missing.
- The one-lap undercut scenario assumes fresh tyres immediately recover early pace and equal pit losses. The overcut scenario assumes a slower early baseline. These simple scenarios omit actual rival pit plans, cold tyre penalties, traffic and service time. A positive gap-adjusted estimate means the hypothetical gain exceeds the current gap.
- Damage uses the strongest of AC's four raw body impact channels. A change is a prompt to check the car. It does not quantify repair time or loss of performance.
