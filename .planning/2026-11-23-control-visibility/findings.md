# Findings

- Choose path uses the ghost button variant. Its border and background are transparent at rest.
- ParameterField wraps the path input and button in one border. The focus outline surrounds both controls.
- The wrapper removes the input border and input outline. The default slate-700 border has low contrast on slate-950.
- Expression mode has an Insert field button inside the same wrapper. It needs a visible action surface too.
- Reuse the desktop CSS and Button component. The n8n Vue design system does not run in this React frontend.

## Verified result

- Inputs and textareas keep their own 1 px slate-500 border and slate-900 background.
- Secondary buttons have a visible border and background at rest.
- The path input focus outline is 2 px. It surrounds only the input.
- Tab moves from the path input to Choose path. Enter calls the directory picker and updates the input.
- Expression mode focuses its textarea. Insert field has its own border and keyboard outline.
- The required textarea keeps a red border and a separate focus outline.
- The control border contrast against its surface is 3.74:1 in Chromium.
- The mode selector stays attached to the input. The field fits in a 960 by 600 window.
- Screenshots and measurements are in before/ and after/. Native calls are mocked.
