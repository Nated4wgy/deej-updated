# Deej V6 enclosure

This is the accepted V6 OpenSCAD model with the left rear USB opening and smaller Barlow lettering. The nine slider and button labels are editable under the corresponding sections of OpenSCAD's Customizer.

Keep the bundled font in the `fonts` folder beside the source. Use `lid_preview` with F5 to check the layout. To export the two-colour lid, render `lid_body` and `lid_text` separately and import both STLs together as one object with multiple parts. Assign contrasting filament colours to the body and lettering. The inlay sits flush with the face and is 0.6 mm deep.

The `label_test_body` and `label_test_text` outputs form a small sample. The `base` output matches the lid, and `usb_test` exports the rear bay for a cable and board fit check.
