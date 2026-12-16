function snapshot(model) {
  return structuredClone({
    slider_mapping: model.slider_mapping,
    display: model.display,
    buttons: model.buttons,
  });
}
function matchesProfile(model, profile) {
  return ['slider_mapping', 'buttons', 'display'].every(
    (key) => JSON.stringify(model[key]) === JSON.stringify(profile[key]),
  );
}

export { snapshot, matchesProfile };
