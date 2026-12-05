/*
 * B103 75 mm dual-channel fader clearance model.
 * X is across the body, Y along the stroke, and Z0 is the mounting face.
 * Based on the supplied dimension drawing. Terminals are omitted.
 */
lever_position = 0.5; // [0:0.01:1]

module b103_fader_reference(position = 0.5) {
    body = [9, 75, 7]; // Nominal outer envelope. Check depth for tight builds.
    mount_pitch = 71;
    travel = 60;
    lever = [1.2, 5, 15];
    assert(position >= 0 && position <= 1);
    color("silver")
        difference() {
            translate([-body[0]/2, -body[1]/2, -body[2]])
                cube(body);
            for (side = [-1, 1])
                translate([0, side*mount_pitch/2, -2])
                    cylinder(d = 2, h = 2.01, $fn = 32);
            translate([-1, -67/2, -0.6])
                cube([2, 67, 0.61]);
        }
    color("gray")
        translate([-lever[0]/2, (position-0.5)*travel-lever[1]/2, -0.65])
            cube([lever[0], lever[1], lever[2]+0.65]);
}

b103_fader_reference(lever_position);
