import React from 'react';
import ReactDOM from 'react-dom';

window.React = React;

function resolvePortalContainer(selector) {
  if (!selector || typeof selector !== 'string') {
    return null;
  }
  const trimmed = selector.trim();
  if (!trimmed) {
    return null;
  }
  if (trimmed[0] === '#') {
    const match = trimmed.match(/^#([^\s>+~.\[:]+)(?:\s+([\s\S]+))?$/);
    if (match) {
      const root = document.getElementById(match[1]);
      if (!root) {
        return null;
      }
      if (!match[2]) {
        return root;
      }
      try {
        return root.querySelector(match[2]);
      } catch (_) {
        return null;
      }
    }
  }
  try {
    return document.querySelector(trimmed);
  } catch (_) {
    return null;
  }
}

const Portal = ({ component: Component, container }) => {
  const target = resolvePortalContainer(container);
  if (!target) {
    return null;
  }
  return ReactDOM.createPortal(
    <div>
      <Component />
    </div>,
    target,
  );
};

class Portals extends React.Component {
  render() {
    return Object.keys(window.synaPortals || {}).map((portal) => {
      const entry = window.synaPortals[portal];
      if (!entry) {
        return null;
      }
      if (Array.isArray(entry)) {
        return entry.map((innerPortal) => {
          if (!innerPortal || !innerPortal.container || resolvePortalContainer(innerPortal.container) === null) {
            return null;
          }

          return (
            <Portal
              key={innerPortal.container}
              component={innerPortal.component}
              container={innerPortal.container}
            />
          );
        });
      }

      if (!entry.container || resolvePortalContainer(entry.container) === null) {
        return null;
      }

      return (
        <Portal
          key={entry.container}
          component={entry.component}
          container={entry.container}
        />
      );
    });
  }
}

function renderPortals() {
  const root = document.getElementById('syna-react-root') || document.querySelector('#react');
  if (root) {
    ReactDOM.render(<Portals />, root);
  }
}

window.synaRenderPortals = renderPortals;
renderPortals();
document.addEventListener('DOMContentLoaded', renderPortals);
