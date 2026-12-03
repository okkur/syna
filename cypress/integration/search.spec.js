describe("Search", () => {
  it("should work in nav fragment and handle no matches", () => {
    cy.visit("/");
    cy.get(".search-results-container").should("be.hidden");
    cy.get("#search-query-nav").type("installation");
    cy.get(".search-results-container").should("be.visible");
    cy.get("#search-results-nav .result").should("have.length.greaterThan", 0);
    cy.get("#search-results-nav .result mark").should("have.length.greaterThan", 0);

    cy.get("#search-query-nav").clear().type("zzzznonexistentquery");
    cy.get("#search-results-nav .result").should("have.length", 0);
    cy.get("#search-results-nav").should("contain", "No matches found");
  });

  it("should work in search fragment and handle no matches", () => {
    cy.visit("/search");
    cy.get("#search-results-index .result").should("have.length", 0);
    cy.get("#search-query-index").type("installation");
    cy.get("#search-results-index .result").should("have.length.greaterThan", 0);
    cy.get("#search-results-index .result mark").should("have.length.greaterThan", 0);

    cy.get("#search-query-index").clear().type("zzzznonexistentquery");
    cy.get("#search-results-index .result").should("have.length", 0);
    cy.get("#search-results-index").should("contain", "No matches found");
  });

  it("should work in nav fragment on subpages", () => {
    cy.visit("/about/");
    cy.get(".search-results-container").should("be.hidden");
    cy.get("#search-query-nav").type("installation");
    cy.get(".search-results-container").should("be.visible");
    cy.get("#search-results-nav .result").should("have.length.greaterThan", 0);
  });
});
