// file deepcode ignore PromiseNotCaughtGeneral: Cypress will fail in case there are any errors
describe('jq-helpers', () => {
  beforeEach('visit js-helpers/jq-helpers dev page', () => {
    cy.visit('/dev/js-helpers/jq-helpers');
  });

  it('should not be null in the special dev page', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers).to.be.a('function');
    });
  });

  it('should find elements using selectors', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers('#index').$nodes).to.have.length(1);
    });
  });

  it('should add and remove classes', () => {
    cy.window()
      .then((win) => {
        win.jqHelpers('#nav').addClass('new-class');
      })
      .then(() => {
        cy.get('#nav').should('have.class', 'new-class');
      })
      .then(() => {
        cy.window().then((win) => {
          win.jqHelpers('#nav').removeClass('new-class');
        });
      })
      .then(() => {
        cy.get('#nav').should('not.have.class', 'new-class');
      });
  });

  it('should read, write, remove element attributes', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers('#nav').attr('role')).to.equal('navigation');
      win.jqHelpers('#nav').attr('role', 'nothing');
      expect(win.jqHelpers('#nav').attr('role')).to.equal('nothing');
      win.jqHelpers('#nav').removeAttr('role');
      expect(win.jqHelpers('#nav').attr('role')).to.equal(null);
    });
  });

  it('should read and set innerHTML of selected element', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers('#empty-content .content-body').html()).to.equal('');
      win
        .jqHelpers('#empty-content .content-body')
        .html('<h3>Not empty now</h3>');
      expect(win.jqHelpers('#empty-content .content-body').html()).to.equal(
        '<h3>Not empty now</h3>',
      );
      expect(() => win.jqHelpers('div').html()).to.throw(
        "Can't get several nodes innerHTML at once",
      );
    });
  });

  it('should append html elements to the selected element', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers('#empty-content .content-body').html()).to.equal('');
      win
        .jqHelpers('#empty-content .content-body')
        .append('<h3>Not empty now</h3>');
      expect(win.jqHelpers('#empty-content .content-body').html()).to.equal(
        '<h3>Not empty now</h3>',
      );
    });
  });

  it('should read and set text content of the selected element', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers('#empty-content .content-body').text()).to.equal('');
      win.jqHelpers('#empty-content .content-body').text('Not empty now');
      expect(win.jqHelpers('#empty-content .content-body').text()).to.equal(
        'Not empty now',
      );
    });
    cy.get('#empty-content .content-body').should('have.text', 'Not empty now');
  });

  it('should read and set value of the selected element', () => {
    cy.window().then((win) => {
      expect(win.jqHelpers('#contact input').val()).to.equal('');
      win.jqHelpers('#contact input').val('value');
      expect(win.jqHelpers('#contact input').val()).to.equal('value');
    });
  });

  it('should serialize form', () => {
    cy.window().then((win) => {
      win.jqHelpers('#contact input').val('value');
      expect(win.jqHelpers('#contact form').serialize()).to.equal('name=value');
      expect(win.jqHelpers('#contact form').serialize(true)).to.equal(
        '{"name":"value"}',
      );
    });
  });

  it('should scroll to a selected element', () => {
    cy.viewport(1200, 400);
    cy.window().then((win) => {
      win.jqHelpers.scrollTo(win.document.scrollingElement, 200, 200);
    });
    cy.window().its('document.scrollingElement.scrollTop').should('equal', 200);
  });
});
