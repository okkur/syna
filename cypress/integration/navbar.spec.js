describe("Navbar", () => {
  it("should display proper breadcrumb", () => {
    cy.visit("/dev");
    cy.get(".breadcrumb li").should("have.length", 1);
    cy.get(".breadcrumb li").should("contain", "Dev section");
    cy.get(".breadcrumb li a").should("have.length", 0);

    cy.visit("/dev/blog");
    cy.get(".breadcrumb li").should("have.length", 2);
    cy.get(".breadcrumb li:nth-child(1) a")
      .should("have.length", 1)
      .and("contain", "Dev section")
      .and("have.attr", "href")
      .and("match", /\/dev\/$/);
    cy.get(".breadcrumb li:nth-child(2)").should("contain", "Blog");
    cy.get(".breadcrumb li:nth-child(2) a").should("have.length", 0);
  });

  it("(mobile) should display navigation when collapse icon is clicked", () => {
    cy.viewport(600, 800);
    cy.visit("/");
    cy.get("#navbarCollapse").should("be.hidden");
    cy.get('[data-toggle="collapse"][data-target="#navbarCollapse"]')
      .should("have.attr", "aria-expanded", "false")
      .click()
      .should("have.attr", "aria-expanded", "true");
    cy.get("#navbarCollapse").should("be.visible");
  });

  it("(mobile) should hide navigation when collapse icon is clicked twice", () => {
    cy.viewport(600, 800);
    cy.visit("/");
    cy.get("#navbarCollapse").should("be.hidden");
    cy.get('[data-toggle="collapse"][data-target="#navbarCollapse"]')
      .should("have.attr", "aria-expanded", "false")
      .click()
      .should("have.attr", "aria-expanded", "true");
    cy.get("#navbarCollapse").should("be.visible");
    cy.get('[data-toggle="collapse"][data-target="#navbarCollapse"]')
      .click()
      .should("have.attr", "aria-expanded", "false");
    cy.get("#navbarCollapse").should("be.hidden");
  });

  it("(mobile) should toggle navigation on subpages and reset on desktop resize", () => {
    cy.viewport(600, 800);
    cy.visit("/about/");
    cy.get("#navbarCollapse").should("be.hidden");
    cy.get('[data-toggle="collapse"][data-target="#navbarCollapse"]')
      .should("have.attr", "aria-expanded", "false")
      .click()
      .should("have.attr", "aria-expanded", "true");
    cy.get("#navbarCollapse").should("be.visible").and("have.class", "show");

    cy.viewport(1280, 900);
    cy.window().trigger("resize");
    cy.get("#navbarCollapse").should("not.have.class", "show").and("be.visible");
    cy.get('[data-toggle="collapse"][data-target="#navbarCollapse"]').should(
      "have.attr",
      "aria-expanded",
      "false"
    );
  });

  it("should link navbar brand to home without hash", () => {
    cy.visit("/about/");
    cy.get(".navbar-brand")
      .should("have.attr", "href", "/")
      .and("not.include", "#");
  });

  it("should isolate search inputs and results across multiple navs in page", () => {
    cy.visit("/dev/nav-multiple/");
    cy.get("#nav-1 .search-container input").focus().type("nav");
    cy.get("#nav-1 .search-container input").should("have.value", "nav");
    cy.get("#nav-2 .search-container input").should("have.value", "");
    cy.get("#nav-1 .search-results-container").should("be.visible");
    cy.get("#search-results-nav-1 .result").should("have.length.greaterThan", 0);
    cy.get("#nav-2 .search-results-container").should("be.hidden");
    cy.get("body").click();
    cy.get("#nav-1 .search-results-container").should("be.hidden");
    cy.get("#nav-1 .search-container input").should("have.value", "");

    cy.get("#nav-2 .search-container input").focus().type("nav");
    cy.get("#nav-2 .search-container input").should("have.value", "nav");
    cy.get("#nav-1 .search-container input").should("have.value", "");
    cy.get("#nav-2 .search-results-container").should("be.visible");
    cy.get("#search-results-nav-2 .result").should("have.length.greaterThan", 0);
    cy.get("#nav-1 .search-results-container").should("be.hidden");
    cy.get("body").click();
    cy.get("#nav-2 .search-results-container").should("be.hidden");
    cy.get("#nav-2 .search-container input").should("have.value", "");
  });
});
