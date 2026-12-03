describe("Form errors", () => {
  beforeEach(() => {
    cy.visit("/fragments/contact/");
  });

  it("should not be displayed by default and submit should start disabled", () => {
    cy.get("#contact .form-group .has-error").should("have.length", 0);
    cy.get("#contact form button.submit-btn").should("be.disabled");
  });

  it("should be displayed if field is touched without input", () => {
    cy.get("#contact .form-group input[name=name]").focus().blur();
    cy.get("#contact #name-error").should("have.class", "has-error");
    cy.get("#contact .form-group .has-error").should("have.length", 1);
    cy.get("#contact form button.submit-btn").should("be.disabled");
  });

  it("should not be displayed if field is touched and filled with valid information", () => {
    cy.fixture("contact").then(({ name }) =>
      cy.get("#contact .form-group input[name=name]").type(name)
    );
    cy.get("#contact #name-error").should("not.have.class", "has-error");
    cy.get("#contact .form-group input[name=name]").should("have.class", "valid");
    cy.get("#contact .form-group .has-error").should("have.length", 0);
  });

  it("should all be displayed if all inputs are touched without input", () => {
    cy.get("#contact .form-group input, #contact .form-group textarea").each(
      ($el) => {
        cy.wrap($el).focus().blur();
      }
    );
    cy.get("#contact #name-error").should("have.class", "has-error");
    cy.get("#contact #email-error").should("have.class", "has-error");
    cy.get("#contact #phone-error").should("have.class", "has-error");
    cy.get("#contact #message-error").should("have.class", "has-error");
    cy.get("#contact .form-group .has-error").should("have.length", 4);
    cy.get("#contact form button.submit-btn").should("be.disabled");
  });

  it("should clear errors and enable submit when all fields are filled with valid information", () => {
    cy.fixture("contact").then((fields) => {
      Object.keys(fields).forEach((field) => {
        cy.get(
          `#contact .form-group ${
            field === "message" ? "textarea" : "input"
          }[name=${field}]`
        ).type(fields[field]);
      });
    });
    cy.get("#contact .form-group .has-error").should("have.length", 0);
    cy.get("#contact form button.submit-btn").should("not.be.disabled");
  });
});
