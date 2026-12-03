// file deepcode ignore PromiseNotCaughtGeneral: Cypress will fail in case there are any errors
describe('head.js', () => {
  describe('stream', () => {
    beforeEach('visit dev page', () => {
      cy.visit('/dev/js-helpers');
    });

    it('should have access to syna.stream', () => {
      cy.window().then((win) => {
        expect(win.syna.stream).to.be.an('object');
        expect(win.syna.stream.subscribe).to.be.a('function');
        expect(win.syna.stream.publish).to.be.a('function');
        expect(win.syna.stream.unsubscribe).to.be.a('function');
      });
    });

    it('should register listeners', () => {
      cy.window().then((win) => {
        const token = win.syna.stream.subscribe('test', () => null);
        expect(token).to.be.a('string');
        expect(win.syna.stream._topics.test).to.be.an('array').with.length(1);
      });
    });

    it('should publish object and string events to listeners with payload', () => {
      cy.window().then((win) => {
        const t = {
          listener: () => null,
          strListener: () => null,
        };

        const spy = cy.spy(t, 'listener');
        const strSpy = cy.spy(t, 'strListener');
        win.syna.stream.subscribe('test', t.listener);
        win.syna.stream.subscribe('test-str', t.strListener);
        win.syna.stream.publish('test', { ok: true });
        win.syna.stream.publish('test-str', 'a:1,b:2');
        cy.wrap(null).should(() => {
          expect(spy).to.have.been.calledOnceWithExactly({ ok: true });
          expect(strSpy).to.have.been.calledOnceWithExactly({ a: '1', b: '2' });
        });
      });
    });

    it('should unregister listeners and stop delivering events', () => {
      cy.window().then((win) => {
        const t = { listener: () => null };
        const spy = cy.spy(t, 'listener');
        const token = win.syna.stream.subscribe('test', t.listener);
        expect(win.syna.stream._topics.test).to.be.an('array').with.length(1);
        win.syna.stream.unsubscribe(token);
        expect(win.syna.stream._topics.test).to.have.length(0);
        win.syna.stream.publish('test', { afterUnsubscribe: true });
        cy.wrap(null).should(() => {
          expect(spy).not.to.have.been.called;
        });
      });
    });
  });

  describe('api', () => {
    beforeEach('visit dev page', () => {
      cy.visit('/dev/js-helpers');
    });

    it('should register items', () => {
      cy.window().then((win) => {
        win.syna.api.register('test', 'testId', true);
        expect(win.syna.api._registry.test).to.be.an('object');
        expect(win.syna.api._registry.test.testId).to.equal(true);
      });
    });

    it('should update item in registry', () => {
      cy.window().then((win) => {
        win.syna.api.register('test', 'testId', true);
        expect(win.syna.api.get('test', 'testId')).to.equal(true);
        win.syna.api.update('test', 'testId', false);
        expect(win.syna.api.get('test', 'testId')).to.equal(false);
        expect(win.syna.api.update('missing', 'testId', true)).to.equal(null);
      });
    });

    it('should get item from registry', () => {
      cy.window().then((win) => {
        win.syna.api.register('test', 'testId', true);
        expect(win.syna.api.get('test', 'testId')).to.equal(true);
        expect(win.syna.api.get('missing', 'testId')).to.equal(null);
      });
    });

    it('should get items from registry', () => {
      cy.window().then((win) => {
        win.syna.api.register('test', 'testId', true);
        expect(win.syna.api.getScope('test')).to.deep.equal({ testId: true });
      });
    });

    it('should turn items from registry to array', () => {
      cy.window().then((win) => {
        win.syna.api.register('test', 'testId', true);
        expect(win.syna.api.toArray('test')).to.deep.equal([true]);
      });
    });

    it('should render a template correctly', () => {
      cy.window().then((win) => {
        expect(
          win.syna.api.renderTemplate(
            `<title>Hello \${ name }</title>
\${ isset testTrue }should be there\${ end }
\${ isset testFalse }should not be there\${ end }`.trim(),
            { testTrue: true, name: 'world' },
          ),
        ).to.equal(`<title>Hello world</title>
should be there
`);
      });
    });
  });
});
