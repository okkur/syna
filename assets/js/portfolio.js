import $ from "./helpers/jq-helpers";

const portfolioItem = $(".portfolio-item.has-modal");
const _default = { innerHTML: "" };

function openPortfolioModal(el) {
  if (!window.syna || typeof window.syna.showModal !== "function") {
    return;
  }
  window.syna.showModal({
    title: (el.querySelector(".title") || _default).innerHTML,
    subtitle: (el.querySelector(".subtitle") || _default).innerHTML,
    content: (el.querySelector(".content") || _default).innerHTML,
    background: (el.querySelector(".portfolio-background") || _default).src,
    image: (el.querySelector(".portfolio-image") || _default).src,
    icon: (el.querySelector(".portfolio-icon") || _default).innerHTML,
    labels: (el.querySelector(".badge-container") || _default).innerHTML,
    size: "md"
  });
}

portfolioItem.on("click", function() {
  openPortfolioModal(this);
});

portfolioItem.on("keydown", function(e) {
  if (e.key === "Enter" || e.key === " ") {
    e.preventDefault();
    openPortfolioModal(this);
  }
});
