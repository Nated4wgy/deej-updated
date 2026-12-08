/*
 * deej 2.0 desktop enclosure, fit v6 with larger editable flush lid labels. Dimensions in mm.
 * Front = Y0. X runs left to right when looking down at the assembled case.
 * Hardware dimensions marked prototype are placeholders for actual measurements.
 */

use <fonts/BarlowSemiCondensed-Bold.ttf>

/* [Output] */
part = "lid_preview"; // [lid_preview,lid_body,lid_text,label_test_body,label_test_text,lid,assembly,exploded,base,fader_test,controls_test,screen_test,display_base_test,display_lid_test,usb_test,button_caps,button_cap_fit,button_carriers]

/* [Slider labels] */
// Left to right as seen from the front. Use an empty string to omit a label.
slider_1_label = "Master";
slider_2_label = "Firefox";
slider_3_label = "Game";
slider_4_label = "Wallpaper";
slider_5_label = "Discord";

/* [Button labels] */
// Front row, left to right.
button_1_label = "Mute Mic";
button_2_label = "Audio Out";
// Row closer to the display, left to right.
button_3_label = "Play/Pause";
button_4_label = "Mute Master";

/* [Enclosure] */
case_width = 202;
case_depth = 106;
face_angle = 45; // [30:1:50]
front_height = 18; // Height to the underside of the lid at the front.
lid_thickness = 3;
floor_thickness = 2.8;
wall = 2.8;
corner_radius = 7;
rear_clearance = 14; // Extra horizontal room below the original lid rim.

/* [Five B103 faders] */
fader_first_x = 20;
fader_spacing = 26;
fader_y = 58;
fader_travel = 60.5; // 60 +/- 0.5 mm per the supplied B103 drawing.
fader_stem_length = 5.2; // 5 +/- 0.2 mm in the direction of travel.
fader_stem_width = 3.5; // Retains the previous side-to-side fit.
fader_clearance = 0.5; // Side-to-side clearance.
fader_end_clearance = 0.3; // Additional total clearance along the stroke.
fader_screw_pitch = 71; // Threaded panel mounts. Set to 0 to omit them.
fader_screw_d = 2.6; // Printed through clearance for M2 x 0.4 screws.

/* [1.47-inch ST7789 display - provisional PCB fit] */
screen_xy = [170, 85]; // Centre of the rear glass pocket, in landscape.
screen_pocket = [36.5, 19.5]; // Original opening size, retained behind the lip.
screen_bezel_cover = 1.2; // Extend the lip over the +X edge (bottom of this LCD).
screen_lip_thickness = 0.8;
screen_corner_radius = 2.3;
screen_pcb_size = [44, 22]; // Fit estimate. Footprint and mounting holes are unmeasured.
screen_pcb_offset = [0, 0];
screen_side_clearance = 0.5;
screen_guide_height = 3;
screen_support_height = 0.6; // Above the underside of the lid.
screen_support_d = 3.8;
screen_support_end_inset = 7;
screen_support_edge_overlap = 1;

/* [Buttons - prototype] */
button_xy = [[155, 20], [181, 20], [155, 50], [181, 50]];
button_cap_d = 8.5;
button_cap_clearance = 0.5; // Diametric running clearance.
switch_body = [6, 6]; // Measure the body without its terminals.
switch_height = 4.3; // From the seating face to the unpressed plunger.
button_travel_gap = 0.25;
button_screw_pitch = 18;
button_screw_d = 2.8;
button_pilot_d = 2.1;
button_cap_extension = 1.2; // Additional reach. The previous print used 0.6 mm.
button_cap_fit_extensions = [0.9, 1.2, 1.5, 1.8]; // Left to right on the test print.

/* [Controller and rear USB access] */
pcb_x = 170;
pcb_size = [28, 57]; // Estimated Hailege dual USB-C PCB, check actual board.
pcb_rear_gap = 0.5; // Inside rear wall to USB end of PCB.
pcb_platform_height = 7.9; // Clearance below the PCB for fitted headers.
usb_opening = [14, 8]; // Clearance for one USB-C cable housing.
usb_port_offset_x = 7; // Left connector when viewed from outside the rear wall.
usb_center_z = 14.5; // Raised 2.7 mm based on the fit photo.

/* [Case fasteners] */
case_hole_inset = 8;
case_end_inset = 18;
case_screw_d = 3.4;
case_pilot_d = 2.7;
case_pilot_depth = 8;
case_boss_d = 9;
display_screw_shift = 3.5; // Move the rear-right screw toward the side wall.

/* [Hidden] */
$fn = 48;
eps = 0.03;
slider_labels = [slider_1_label, slider_2_label, slider_3_label,
                 slider_4_label, slider_5_label];
button_labels = [button_1_label, button_2_label, button_3_label, button_4_label];
label_font = "Barlow Semi Condensed:style=Bold";
label_size = 3.9;
button_label_size = 3.5;
label_spacing = 1.26; // Keep the widened strokes separated.
label_stroke_offset = 0.10; // Expand each edge of the inlay in the lid plane, in mm.
label_inlay_depth = 0.6;
label_ascii_advances = [ // Bundled Barlow Semi Condensed Bold hmtx table, ASCII 32–126.
    200, 311, 352, 651, 508, 795, 654, 169, 329, 329, 380, 462, 238, 370, 247,
    444, 511, 319, 499, 487, 544, 488, 488, 451, 490, 482, 319, 274, 462, 462,
    462, 479, 786, 577, 545, 536, 547, 511, 490, 540, 554, 246, 518, 558, 499,
    631, 590, 547, 531, 527, 543, 520, 526, 554, 555, 783, 553, 546, 485, 381,
    444, 381, 448, 472, 226, 487, 505, 486, 505, 492, 342, 498, 497, 237, 235,
    491, 227, 755, 497, 503, 508, 508, 354, 457, 335, 496, 478, 698, 488, 464,
    416, 360, 194, 360, 512
];
screen_window = screen_pocket - [screen_bezel_cover, 0];
screen_window_xy = screen_xy - [screen_bezel_cover/2, 0];
screen_support_y = screen_pcb_size[1]/2 + screen_support_d/2 - screen_support_edge_overlap;
display_test_origin = screen_xy + screen_pcb_offset - screen_pcb_size/2 - [3, 3];
display_test_size = [case_width, case_depth] - display_test_origin;
display_test_depth = case_pilot_depth + 2;
button_flange_h = 1.4;
button_actuator_h = 1.1;
button_seat_z = lid_thickness + button_flange_h + button_actuator_h
                + button_travel_gap + switch_height;
seam = 0.3;
slot_size = [fader_stem_width + fader_clearance,
             fader_travel + fader_stem_length + fader_end_clearance];
base_depth = case_depth*cos(face_angle);
rear_height = front_height + case_depth*sin(face_angle);
rear_wall_y = base_depth + rear_clearance;
relief_drop = 22; // Vertical distance below the lid plane to full clearance.
pcb_rear_y = rear_wall_y - wall - pcb_rear_gap;
pcb_front_y = pcb_rear_y - pcb_size[1];
case_screws = [
    for (x = [case_hole_inset, case_width - case_hole_inset],
         y = [case_end_inset, case_depth - case_end_inset])
        [x + (x == case_width - case_hole_inset &&
              y == case_depth - case_end_inset ? display_screw_shift : 0), y]
];

assert(display_screw_shift >= 0 &&
       case_hole_inset - display_screw_shift - case_screw_d/2 >= wall-eps,
       "Leave the lid screw clearance hole one wall thickness from the side.");
assert(label_inlay_depth > 0 && label_inlay_depth < lid_thickness,
       "The text inlay must fit within the lid thickness.");
assert(wall > 0 && corner_radius > wall && lid_thickness > 0);
assert(usb_center_z - usb_opening[1]/2 > floor_thickness &&
       usb_center_z + usb_opening[1]/2 < rear_height-wall*tan(face_angle),
       "USB opening must stay between the floor and top of the rear wall.");
assert(fader_screw_pitch == 0 ||
       fader_screw_pitch/2 - fader_screw_d/2 - slot_size[1]/2 >= 1.19,
       "Leave 1.2 mm of plastic between the screw and stem openings.");
assert(screen_corner_radius >= 0 && 2*screen_corner_radius < min(screen_window),
       "Screen corner radius must fit within the opening.");
assert(screen_lip_thickness > 0 && screen_lip_thickness < lid_thickness,
       "The front lip must be thinner than the lid.");
assert(screen_support_y - screen_support_d/2 >
       screen_pocket[1]/2 + abs(screen_pcb_offset[1]),
       "PCB supports must clear the rear glass pocket.");
assert(screen_support_height > 0 && screen_support_height < screen_guide_height,
       "The PCB supports must sit below the guide tops.");
assert(pcb_front_y > wall, "Controller must fit on the floor.");
assert(case_end_inset*cos(face_angle) >
       wall + case_pilot_depth*sin(face_angle) + case_pilot_d/2,
       "Rear lid screw needs clearance from the outside wall.");

module rounded_rect(size, radius) {
    translate([radius, radius])
        offset(r = radius)
            square([size[0] - 2*radius, size[1] - 2*radius]);
}

module panel_outline() {
    rounded_rect([case_width, case_depth], corner_radius);
}

module fader_cutouts(x) {
    translate([x, fader_y])
        hull()
            for (y = [-(slot_size[1]-slot_size[0])/2,
                        (slot_size[1]-slot_size[0])/2])
                translate([0, y]) circle(d = slot_size[0]);
    if (fader_screw_pitch > 0)
        for (side = [-1, 1])
            translate([x, fader_y + side*fader_screw_pitch/2])
                circle(d = fader_screw_d);
}

module control_cutouts() {
    translate(screen_window_xy - screen_window/2)
        rounded_rect(screen_window, screen_corner_radius);
    for (xy = button_xy)
        translate(xy) circle(d = button_cap_d + button_cap_clearance);
}

module display_mounts() {
    // Rails locate the PCB. Four small pads support the edges without using
    // mounting holes. Tape across the rails retains the board after fitting.
    for (side = [-1, 1])
        translate([screen_xy[0] + screen_pcb_offset[0] - screen_pcb_size[0]/2 + 6,
                   screen_xy[1] + screen_pcb_offset[1]
                       + side*(screen_pcb_size[1]/2 + screen_side_clearance + 0.8) - 0.8,
                   lid_thickness-eps])
            cube([screen_pcb_size[0]-12, 1.6, screen_guide_height+eps]);
    for (end = [-1, 1], side = [-1, 1])
        translate([screen_xy[0] + screen_pcb_offset[0]
                       + end*(screen_pcb_size[0]/2-screen_support_end_inset),
                   screen_xy[1] + screen_pcb_offset[1] + side*screen_support_y,
                   lid_thickness-eps])
            cylinder(d = screen_support_d, h = screen_support_height+eps);
}

module button_mounts() {
    // M2.5 screws pass through the carrier and thread into these blind pilots.
    for (xy = button_xy, side = [-1, 1])
        translate([xy[0], xy[1]+side*button_screw_pitch/2, lid_thickness-eps])
            difference() {
                cylinder(d = 5, h = button_seat_z-lid_thickness+eps);
                translate([0, 0, button_seat_z-lid_thickness+eps-4])
                    cylinder(d = button_pilot_d, h = 4+eps);
            }
}

module button_cap(extension = button_cap_extension) {
    // External face down on the print bed. The flange traps the cap under the lid.
    proud = 1.3;
    stem_h = lid_thickness + proud;
    cylinder(d1 = button_cap_d-1, d2 = button_cap_d, h = 0.5);
    translate([0, 0, 0.5-eps])
        cylinder(d = button_cap_d, h = stem_h-0.5+eps);
    translate([0, 0, stem_h-eps])
        cylinder(d1 = button_cap_d, d2 = button_cap_d+2,
                 h = button_flange_h+eps);
    translate([0, 0, stem_h+button_flange_h-eps])
        cylinder(d = 2.8, h = button_actuator_h+extension+eps);
}

module button_carrier() {
    // Glue or tape the wired switch to the seat, centre the plunger.
    // Open X ends leave space for terminals and wires.
    thickness = 2;
    difference() {
        hull()
            for (side = [-1, 1])
                translate([0, side*button_screw_pitch/2, 0])
                    cylinder(d = 9, h = thickness);
        for (side = [-1, 1])
            translate([0, side*button_screw_pitch/2, -eps])
                cylinder(d = button_screw_d, h = thickness+2*eps);
    }
    for (side = [-1, 1])
        translate([-switch_body[0]/2,
                   side*(switch_body[1]/2+0.25+0.5)-0.5, thickness-eps])
            cube([switch_body[0], 1, 1+eps]);
}

function label_glyph_advance(char) =
    let(code = ord(char))
        code >= 32 && code <= 126 ? label_ascii_advances[code - 32] : 1000;

function label_advance(value, index = 0, total = 0) =
    index == len(value) ? total
        : label_advance(value, index + 1, total + label_glyph_advance(value[index]));

module fitted_label(value, width, size = label_size) {
    if (len(value) > 0) {
        // OpenSCAD 2021.01 exposes font points at 100 units per inch.
        font_scale = size * (100/72) / 1000;
        cap_height = 700 * font_scale;
        available = width - 2*label_stroke_offset;
        estimated = label_advance(value) * font_scale * label_spacing + 0.20;
        width_scale = available / max(available, estimated);
        translate([0, -cap_height/2])
            offset(r = label_stroke_offset, $fn = 16)
                scale([width_scale, 1])
                    text(value, size = size, font = label_font, spacing = label_spacing,
                         halign = "center", valign = "baseline");
    }
}

module lid_labels() {
    fader_label_y = fader_y - max(fader_screw_pitch/2, slot_size[1]/2) - 9.5;
    for (i = [0:4])
        translate([fader_first_x + i*fader_spacing, fader_label_y])
            fitted_label(slider_labels[i], fader_spacing - 2);
    for (i = [0:3])
        translate(button_xy[i] - [0, (button_cap_d+button_cap_clearance)/2 + 5.2])
            fitted_label(button_labels[i], 24, button_label_size);
}

module lid_text() {
    // The inlay and the lid face both start at Z=0 in print coordinates.
    linear_extrude(label_inlay_depth) lid_labels();
}

module lid(outline = "full", label_pockets = false) {
    // Draw in assembled XY coordinates, with positive Z pointing inward.
    difference() {
        lid_panel(outline);
        if (outline == "full" && label_pockets) lid_text();
        if (outline != "fader")
            translate([screen_xy[0]-screen_pocket[0]/2,
                       screen_xy[1]-screen_pocket[1]/2, screen_lip_thickness])
                linear_extrude(lid_thickness-screen_lip_thickness+eps)
                    rounded_rect(screen_pocket, screen_corner_radius);
    }
    if (outline != "fader") display_mounts();
    if (outline == "full" || outline == "controls") button_mounts();
}

module lid_panel(outline) {
    linear_extrude(lid_thickness)
        difference() {
            if (outline == "full") panel_outline();
            if (outline == "fader")
                translate([fader_first_x-9, fader_y])
                    translate([0, -(max(fader_screw_pitch+fader_screw_d, slot_size[1])+8)/2])
                        square([18, max(fader_screw_pitch+fader_screw_d, slot_size[1])+8]);
            if (outline == "screen")
                translate(screen_xy + screen_pcb_offset)
                    square(screen_pcb_size + [8, 8], center = true);
            if (outline == "controls")
                intersection() {
                    panel_outline();
                    translate([fader_first_x+4.5*fader_spacing, 0])
                        square([case_width, case_depth]);
                }
            for (i = [0:4])
                fader_cutouts(fader_first_x+i*fader_spacing);
            control_cutouts();
            if (outline == "full")
                for (xy = case_screws)
                    translate(xy) circle(d = case_screw_d);
        }
}

module controller_platform() {
    // Tape the middle underside of the PCB to the raised pad.
    // Room beside the pad keeps the two underside header rows clear.
    translate([pcb_x-6, pcb_front_y+7, floor_thickness-eps])
        cube([12, pcb_size[1]-15, pcb_platform_height+eps]);
    for (side = [-1, 1])
        translate([pcb_x + side*(pcb_size[0]/2 + 1.25)-1,
                   pcb_front_y+12, floor_thickness-eps])
            cube([2, 12, pcb_platform_height+2.8+eps]);
}

module face_coordinates() {
    translate([0, 0, front_height]) rotate([face_angle, 0, 0]) children();
}

module below_face() {
    face_coordinates()
        translate([-eps, -2*rear_height, -2*rear_height])
            cube([case_width+2*eps, case_depth+4*rear_height, 2*rear_height]);
}

module base_profile(extra_depth, inset) {
    if (inset == 0)
        scale([1, cos(face_angle)])
            rounded_rect([case_width, case_depth+extra_depth/cos(face_angle)],
                         corner_radius);
    else
        translate([inset, inset])
            rounded_rect([case_width-2*inset, base_depth+extra_depth-2*inset],
                         corner_radius-inset);
}

module base_envelope(inset = 0, bottom = 0) {
    // Build horizontal profiles in a coordinate system whose Z=0 is the
    // lid plane. The rear wall flares below that plane while the rim stays put.
    intersection() {
        multmatrix([[1, 0, 0, 0],
                    [0, 1, 0, 0],
                    [0, tan(face_angle), 1, front_height],
                    [0, 0, 0, 1]])
            union() {
                hull() {
                    translate([0, 0, -eps])
                        linear_extrude(2*eps) base_profile(0, inset);
                    translate([0, 0, -relief_drop-eps])
                        linear_extrude(2*eps) base_profile(rear_clearance, inset);
                }
                translate([0, 0, -2*rear_height])
                    linear_extrude(2*rear_height-relief_drop)
                        base_profile(rear_clearance, inset);
            }
        translate([0, 0, bottom])
            cube([case_width, rear_wall_y+eps, rear_height+eps]);
    }
}

module base_walls() {
    difference() {
        base_envelope();
        base_envelope(wall, floor_thickness);
    }
}

module screw_towers() {
    for (xy = case_screws)
        translate([xy[0], xy[1]*cos(face_angle), floor_thickness-eps])
            linear_extrude(rear_height)
                hull()
                    for (shift = [0, case_pilot_depth*sin(face_angle)])
                        translate([0, shift]) circle(d = case_boss_d);
}

module base() {
    difference() {
        intersection() {
            below_face();
            base_envelope();
            union() {
                base_walls();
                screw_towers();
                controller_platform();
            }
        }
        face_coordinates()
            for (xy = case_screws)
                translate([xy[0], xy[1], -case_pilot_depth])
                    cylinder(d = case_pilot_d, h = case_pilot_depth+eps);
        translate([pcb_x+usb_port_offset_x-usb_opening[0]/2, rear_wall_y+eps,
                   usb_center_z-usb_opening[1]/2])
            rotate([90, 0, 0])
                linear_extrude(wall+2*eps)
                    rounded_rect(usb_opening, 2);
    }
}

module display_base_test() {
    // Crop the real tower and corner walls around the lid plane.
    translate([-display_test_origin[0], -display_test_origin[1], display_test_depth])
        intersection() {
            rotate([-face_angle, 0, 0])
                translate([0, 0, -front_height]) base();
            translate([display_test_origin[0], display_test_origin[1], -display_test_depth])
                cube([display_test_size[0]+eps, display_test_size[1]+eps, display_test_depth+eps]);
        }
}

module display_lid_test() {
    // The adjacent PCB guides and screw hole match the complete lid.
    translate([-display_test_origin[0], case_depth, 0])
        mirror([0, 1, 0])
            intersection() {
                lid();
                translate([display_test_origin[0], display_test_origin[1], -eps])
                    cube([display_test_size[0]+eps, display_test_size[1]+eps,
                          lid_thickness+screen_guide_height+2*eps]);
            }
}

module usb_test() {
    // Keep the real bay floor, board guides and USB opening at full scale.
    test_width = max(pcb_size[0]+8, 2*abs(usb_port_offset_x)+usb_opening[0]+6);
    translate([-pcb_x+test_width/2, -pcb_front_y+3, 0])
        intersection() {
            base();
            translate([pcb_x-test_width/2, pcb_front_y-3, 0])
                cube([test_width, rear_wall_y-pcb_front_y+3,
                      usb_center_z+usb_opening[1]/2+3]);
        }
}

module assembly(gap) {
    color("#353940") base();
    face_coordinates()
        translate([0, 0, lid_thickness+gap])
            mirror([0, 0, 1]) {
                color("#577a91") lid(label_pockets = true);
                color("#e6e7eb") lid_text();
            }
    if ($preview)
        color("#e8a052")
            face_coordinates()
                for (xy = button_xy)
                    translate([xy[0], xy[1], lid_thickness+gap+1.3-button_travel_gap])
                        mirror([0, 0, 1]) button_cap();
}

module print_lid(outline = "full", label_pockets = false) {
    // Turn the assembled lid over about X to put its outside face on the bed.
    translate([0, case_depth, 0])
        mirror([0, 1, 0]) lid(outline, label_pockets);
}

module print_lid_text() {
    translate([0, case_depth, 0]) mirror([0, 1, 0]) lid_text();
}

module label_test_text() {
    labels = [slider_labels[3], button_labels[3]];
    // The same printed orientation, thickness and width as the lid inlay.
    translate([0, 14, 0]) mirror([0, 1, 0])
        linear_extrude(label_inlay_depth)
            for (i = [0:1])
                translate([14 + 26*i, 7])
                    fitted_label(labels[i], i == 0 ? fader_spacing - 2 : 24,
                                 i == 0 ? label_size : button_label_size);
}

module label_test_body() {
    difference() {
        linear_extrude(lid_thickness) rounded_rect([54, 14], 2);
        label_test_text();
    }
}

module lid_preview() {
    // Show the outside face up so the labels read normally while editing.
    translate([0, 0, lid_thickness]) mirror([0, 0, 1]) {
        color("#e6e7eb") lid(label_pockets = true);
        color("#35465b") lid_text();
    }
}

if (part == "lid_preview") lid_preview();
if (part == "assembly") assembly(seam);
if (part == "exploded") assembly(22);
if (part == "lid") print_lid();
if (part == "lid_body") print_lid(label_pockets = true);
if (part == "lid_text") print_lid_text();
if (part == "label_test_body") label_test_body();
if (part == "label_test_text") label_test_text();
if (part == "base") base();
if (part == "fader_test") print_lid("fader");
if (part == "controls_test") print_lid("controls");
if (part == "screen_test") print_lid("screen");
if (part == "display_base_test") display_base_test();
if (part == "display_lid_test") display_lid_test();
if (part == "usb_test") usb_test();

if (part == "button_caps")
    for (i = [0:len(button_xy)-1]) translate([14*i, 0, 0]) button_cap();
if (part == "button_carriers")
    for (i = [0:len(button_xy)-1]) translate([14*i, 0, 0]) button_carrier();

if (part == "button_cap_fit")
    for (i = [0:len(button_cap_fit_extensions)-1]) translate([14*i, 0, 0]) button_cap(button_cap_fit_extensions[i]);
