describe("Image Fallthrough", () => {
  const baseUrl = (Cypress.config("baseUrl") || "http://localhost:1313").replace(
    /\/$/,
    ""
  );

  it("should display image from fragment", () => {
    cy.visit("/dev/resource-fallthrough/fragment/");
    cy.get("#hero .header-image").should(
      "have.css",
      "background-image",
      `url("${baseUrl}/dev/resource-fallthrough/fragment/hero/resource_logo.svg")`
    );
    cy.get("#nav img")
      .should("have.attr", "src")
      .and("include", "/dev/resource-fallthrough/fragment/nav/resource_logo.svg");
    cy.get("#item img")
      .should("have.attr", "src")
      .and("include", "/dev/resource-fallthrough/fragment/item/resource_logo.svg");
    cy.get("#footer img")
      .should("have.attr", "src")
      .and("include", "/dev/resource-fallthrough/fragment/footer/resource_logo.svg");
  });

  it("should display image from page", () => {
    cy.visit("/dev/resource-fallthrough/page/");
    cy.get("#hero .header-image").should(
      "have.css",
      "background-image",
      `url("${baseUrl}/dev/resource-fallthrough/page/resource_logo.svg")`
    );
    cy.get("#nav img")
      .should("have.attr", "src")
      .and("include", "/dev/resource-fallthrough/page/resource_logo.svg");
    cy.get("#item img")
      .should("have.attr", "src")
      .and("include", "/dev/resource-fallthrough/page/resource_logo.svg");
    cy.get("#footer img")
      .should("have.attr", "src")
      .and("include", "/dev/resource-fallthrough/page/resource_logo.svg");
  });

  it("should display image from global", () => {
    cy.visit("/dev/resource-fallthrough/global/");
    cy.get("#hero .header-image").should(
      "have.css",
      "background-image",
      `url("${baseUrl}/images/resource_logo.svg")`
    );
    cy.get("#nav img")
      .should("have.attr", "src")
      .and("include", "/images/resource_logo.svg");
    cy.get("#item img")
      .should("have.attr", "src")
      .and("include", "/images/resource_logo.svg");
    cy.get("#footer img")
      .should("have.attr", "src")
      .and("include", "/images/resource_logo.svg");
  });
});
