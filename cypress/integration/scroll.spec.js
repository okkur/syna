describe('Scroll', () => {
  it('should display scroll to top button when scrolled a bit', () => {
    cy.visit('/');
    cy.get('.scroll-to-top').should('be.hidden');
    cy.scrollTo(0, 500);
    cy.get('.scroll-to-top').should('be.visible');
  });

  it('should scroll to top when button is clicked', () => {
    cy.visit('/');
    cy.scrollTo(0, 500);
    cy.get('.scroll-to-top').should('be.visible').click();
    cy.window().its('scrollY').should('equal', 0);
    cy.get('.scroll-to-top').should('be.hidden');
  });

  it('should highlight matching scroll-spy anchor when scrolling past a fragment', () => {
    cy.visit('/');
    cy.window().then((win) => {
      const target = Array.from(win.document.querySelectorAll('.fragment[id]')).find(
        (el) => el.id && el.getBoundingClientRect().top > 200,
      );
      expect(target).to.not.equal(undefined);
      const spy = win.document.querySelector('.scroll-spy');
      const link = win.document.createElement('a');
      link.setAttribute('href', `${win.location.pathname}#${target.id}`);
      link.setAttribute('data-cy', 'scroll-spy-target');
      const stale = win.document.createElement('a');
      stale.setAttribute('href', `${win.location.pathname}#other`);
      stale.setAttribute('data-cy', 'scroll-spy-stale');
      stale.classList.add('active');
      spy.appendChild(link);
      spy.appendChild(stale);

      cy.scrollTo(0, target.getBoundingClientRect().top + win.scrollY - 20);
      cy.get('[data-cy="scroll-spy-target"]').should('have.class', 'active');
      cy.get('[data-cy="scroll-spy-stale"]').should('not.have.class', 'active');
    });
  });
});

describe("Content fragment's sidebar scroll", () => {
  it('should not be scrollable when does not overflow', () => {
    cy.visit('/dev/sidebar-behavior/');
    cy.viewport(1200, 1200);
    cy.get('#content .content-sidebar-body').should((sidebar) => {
      expect(sidebar.prop('clientHeight')).to.be.at.least(
        sidebar.prop('scrollHeight'),
      );
    });
  });

  it('should be scrollable when it overflows', () => {
    cy.visit('/dev/sidebar-behavior/');
    cy.viewport(1200, 500);
    cy.get('#content .content-sidebar-body').should((sidebar) => {
      expect(sidebar.prop('clientHeight')).to.be.lessThan(
        sidebar.prop('scrollHeight'),
      );
    });
  });
});
