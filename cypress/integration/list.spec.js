describe("List fragment", () => {
  const getArticlePathnames = (selector) =>
    cy.get(`${selector} article a`).then(($links) =>
      Cypress._.map($links, (a) => new URL(a.href).pathname).sort()
    );

  it("should display pages from same, specific section, with subsections and with subsection leaves", () => {
    cy.visit("/dev/list");

    cy.get("#upper-leaves article").should("have.length", 2);
    getArticlePathnames("#upper-leaves").should("deep.equal", [
      "/dev/list/page-1/",
      "/dev/list/page-2/",
    ]);
    cy.get("#upper-leaves")
      .should("not.contain", "Section 1")
      .and("not.contain", "Section 2");

    cy.get("#branches article").should("have.length", 4);
    getArticlePathnames("#branches").should("deep.equal", [
      "/dev/list/page-1/",
      "/dev/list/page-2/",
      "/dev/list/section-1/",
      "/dev/list/section-2/",
    ]);

    cy.get("#leaves article").should("have.length", 8);
    getArticlePathnames("#leaves").should("deep.equal", [
      "/dev/list/page-1/",
      "/dev/list/page-2/",
      "/dev/list/section-1/",
      "/dev/list/section-1/page-1/",
      "/dev/list/section-1/page-2/",
      "/dev/list/section-2/",
      "/dev/list/section-2/page-1/",
      "/dev/list/section-2/page-2/",
    ]);
  });
});
