describe("Modal", () => {
  it("should display modal with item details, stay open on inner click, and close on dismiss or backdrop click", () => {
    cy.visit("/fragments/portfolio/");
    cy.waitForResource("syna-main.min", "script");
    cy.get(".modal.show").should("have.length", 0);
    cy.get("body").should("not.have.class", "modal-open");

    cy.get(".portfolio-item.has-modal")
      .first()
      .then(($item) => {
        const expectedTitle = $item.find(".title").text().trim();
        const expectedSubtitle = $item.find(".subtitle").text().trim();
        expect(expectedTitle).to.equal("Second Title");
        expect(expectedSubtitle).to.not.equal("");

        cy.wrap($item).click();
        cy.get("body").should("have.class", "modal-open");
        cy.get(".modal.show").should("have.length", 1);
        cy.get(".modal.show .title").should("have.text", expectedTitle);
        cy.get(".modal.show .subtitle").should("have.text", expectedSubtitle);
        cy.get(".modal.show .modal-background-image")
          .should("have.attr", "src")
          .and("not.be.empty");
        cy.get(".modal.show .badge-container")
          .should("contain", "Animal")
          .and("contain", "Cat");
        cy.get(".modal.show .modal-body .content")
          .should("not.have.class", "hidden")
          .and("contain", "Ante in nibh");

        // Clicking inside .modal-dialog must not close the modal
        cy.get(".modal.show .modal-dialog .modal-body").click();
        cy.get(".modal.show").should("have.length", 1);

        // Dismiss via close button
        cy.get('.modal.show [data-dismiss="modal"]').click();
        cy.get(".modal.show").should("have.length", 0);
        cy.get("body").should("not.have.class", "modal-open");

        // Reopen and dismiss via backdrop click outside .modal-dialog
        cy.wrap($item).click();
        cy.get(".modal.show").should("have.length", 1);
        cy.get(".modal.show").click("topLeft");
        cy.get(".modal.show").should("have.length", 0);
        cy.get("body").should("not.have.class", "modal-open");
      });
  });
});
