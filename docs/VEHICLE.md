# Reading the vehicle data

Four-wheel values run **front left / front right / rear left / rear right**. Ride height runs **front / rear**. The pit wall updates most readouts about six times per second while driving. A missing or implausible group appears as unavailable. Demo mode supplies synthetic readings.

## Tyres and brakes

- **Pressure** shows psi and the change since the first usable reading out of the pits. Compare the change on the same tyres after several laps. A pit visit, compound change or reconnect starts a fresh baseline.
- **Core vs reference** compares mean core temperature with the same position on your coaching lap. If you are more than 10 °C cooler, the last ten seconds of warming may support a rough countdown until you reach the comparison band. Estimates require a matching compound and a rise of 0.05–2 °C/s, with a forecast between 1 and 180 seconds. The comparison band is specific to your recorded lap. It cannot establish an ideal pressure or a safe grip level.
- **Surface middle** is the tread centre reading. **Inner − outer** is positive when the inside is hotter. Check for sustained patterns after several comparable laps before changing camber or pressure.
- **Brakes** shows each reported brake temperature. Compare the same point after a braking zone. The simulator may provide no temperature on some cars.

## Chassis and wheel behaviour

- **Suspension** shows live travel and the range observed this lap in mm. **Ride** shows current and minimum positive axle heights. **Platform check** flags a reported ride height below 5 mm or at least 25 mm of wheel movement within 60 ms. These are prompts to inspect kerbs, bumps and clearance. Contact with the track cannot be confirmed from height alone.
- **Wheel speed check** estimates a lock risk under braking when one wheel runs below 65% of road speed. Under power it flags spin when a wheel runs more than 12% and 8 km/h above road speed. Both checks start at 30 km/h. Wheel lift, changes in effective tyre radius and tight bends can trigger them.
- **Yaw** measures rotation in degrees per second. The balance hint compares steering and rotation with your reference at similar speeds. A discrepancy must persist for at least 0.25 seconds.
- **ABS / TC** shows the two raw simulator channels. Zero can mean an inactive or unsupported channel. Original AC does not reliably distinguish intervention events from settings across cars. Avoid interpreting these numbers as intervention counts.

## Relative load

Apex Hunter compares combined lateral and longitudinal acceleration with the 98th percentile of loaded samples from your current reference. It groups speed in 40 km/h bands and includes the adjacent bands. It requires at least 25 samples of 0.45–6 g, at least 25 km/h, a valid lap and compatible tyres and grip. **100% means you matched the observed high load** in that speed range. Values above 100% are possible. The percentage cannot tell you how much grip remains.

Additional chassis channels are live only. The [original AC memory layout](https://github.com/mplutka/tm-bt-led/blob/ab610f6669bdbbdd7dacd5648916929272277648/AssettoCorsaSharedMemory/SharedFileOut.h#L67-L129) defines the brake and tyre extensions. Older or shorter data pages can still provide the core driving channels.

[Back to setup](../README.md)
