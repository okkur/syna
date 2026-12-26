import React from 'react';
import ReactDOM from 'react-dom';

window.React = React;

const Portal = ({ component: Component, container }) => {
  const target = container ? document.querySelector(container) : null;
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
          if (!innerPortal || !innerPortal.container || document.querySelector(innerPortal.container) === null) {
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

      if (!entry.container || document.querySelector(entry.container) === null) {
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
  const root = document.querySelector('#react');
  if (root) {
    ReactDOM.render(<Portals />, root);
  }
}

window.synaRenderPortals = renderPortals;
renderPortals();
document.addEventListener('DOMContentLoaded', renderPortals);
