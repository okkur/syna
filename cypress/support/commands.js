function waitForResourceToLoad(fileName, type, timeout = 10000) {
  const resourceCheckInterval = 40;
  const start = Date.now();

  return new Cypress.Promise((resolve, reject) => {
    const checkIfResourceHasBeenLoaded = () => {
      const resource = cy
        .state('window')
        .performance.getEntriesByType('resource')
        .filter((entry) => !type || entry.initiatorType === type)
        .find((entry) => entry.name.includes(fileName));

      if (resource) {
        resolve(resource);
        return;
      }

      if (Date.now() - start >= timeout) {
        reject(
          new Error(
            `Timed out after ${timeout}ms waiting for resource "${fileName}"${type ? ` (type: ${type})` : ''}`,
          ),
        );
        return;
      }

      setTimeout(checkIfResourceHasBeenLoaded, resourceCheckInterval);
    };

    checkIfResourceHasBeenLoaded();
  });
}

Cypress.Commands.add('waitForResource', waitForResourceToLoad);
