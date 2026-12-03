describe("Fragment structure", () => {
  beforeEach(() => {
    cy.visit("/dev/fragment-fallthrough");
  });

  it("should display fragments from global and suppress hidden fragments", () => {
    cy.get("#nav").should("have.length", 1);
    cy.get("#hero").should("have.length", 1);
    cy.get("#content").should("have.length", 1);
    cy.get("#copyright").should("have.length", 1);
    cy.get("#footer").should("have.length", 1);
    cy.get("#hidden").should("have.length", 0);
    cy.get("body").should("not.contain", "If you're seeing this");
  });

  it("should support fragment and config fallthrough", () => {
    cy.get("#hero .hero-subtitle").should(
      "contain",
      "If you see this, directory fragment fallthrough is working"
    );
    cy.get("#content h2").should("contain", "Content fragment from Page");
    cy.get("#content .title-container h2").should(
      "not.have.css",
      "color",
      "rgb(255, 0, 0)"
    );
    cy.get("#copyright .copyright-notice").should(
      "contain",
      "This is loaded from globals of the current section"
    );
  });
});
