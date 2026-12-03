describe("List fragment", () => {
  it("should display pages from same, specific section, with subsections and with subsection leaves", () => {
    cy.visit("/dev/list");

    cy.get("#upper-leaves article").should("have.length", 2);
    cy.get("#upper-leaves").should("contain", "Page 1").and("contain", "Page 2");

    cy.get("#branches article").should("have.length", 4);
    cy.get("#branches")
      .should("contain", "Section 1")
      .and("contain", "Section 2");

    cy.get("#leaves article").should("have.length", 8);
    cy.get("#leaves")
      .should("contain", "Section 1")
      .and("contain", "Section 2")
      .and("contain", "Page 1")
      .and("contain", "Page 2");
  });
});
