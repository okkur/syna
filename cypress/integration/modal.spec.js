describe("Modal", () => {
  it("should display modal with item details and close on dismiss", () => {
    cy.visit("/fragments/portfolio/");
    cy.waitForResource("syna-main.min", "script");
    cy.get(".modal.show").should("have.length", 0);
    cy.get("body").should("not.have.class", "modal-open");

    cy.get(".portfolio-item.has-modal")
      .first()
      .then(($item) => {
        const expectedTitle = $item.find(".title").text().trim();
        const expectedSubtitle = $item.find(".subtitle").text().trim();

        cy.wrap($item).click();
        cy.get("body").should("have.class", "modal-open");
        cy.get(".modal.show").should("have.length", 1);
        cy.get(".modal.show .title").should("have.text", expectedTitle);
        if (expectedSubtitle) {
          cy.get(".modal.show .subtitle").should("have.text", expectedSubtitle);
        }

        cy.get('.modal.show [data-dismiss="modal"]').click();
        cy.get(".modal.show").should("have.length", 0);
        cy.get("body").should("not.have.class", "modal-open");
      });
  });
});
