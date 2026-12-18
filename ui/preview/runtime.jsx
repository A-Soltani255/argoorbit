import React from "react";
import {createRoot} from "react-dom/client";
window.React = React;
const root = createRoot(document.querySelector("#root"));
window.extensionsAPI = {
  registerResourceExtension() {},
  registerSystemLevelExtension(Component) {root.render(<Component />);}
};
