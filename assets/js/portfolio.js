import $ from "./helpers/jq-helpers";

const portfolioItem = $(".portfolio-item.has-modal");
const _default = { innerHTML: "" };

function openPortfolioModal(el) {
  if (!window.syna || typeof window.syna.showModal !== "function") {
    return;
  }
  const backgroundEl = el.querySelector(".portfolio-background");
  const imageEl = el.querySelector(".portfolio-image");
  window.syna.showModal({
    title: (el.querySelector(".title") || _default).innerHTML,
    subtitle: (el.querySelector(".subtitle") || _default).innerHTML,
    content: (el.querySelector("template.content, .content") || _default).innerHTML,
    background: backgroundEl ? backgroundEl.src : undefined,
    backgroundAlt: backgroundEl ? backgroundEl.alt : "",
    image: imageEl ? imageEl.src : undefined,
    imageAlt: imageEl ? imageEl.alt : "",
    icon: (el.querySelector(".portfolio-icon") || _default).innerHTML,
    labels: (el.querySelector(".badge-container") || _default).innerHTML,
    imageFit: el.classList.contains("image-fit-cover") ? "cover" : "contain",
    size: "md"
  });
}

portfolioItem.on("click", function() {
  openPortfolioModal(this);
});

portfolioItem.on("keydown", function(e) {
  if (e.target && e.target.classList && e.target.classList.contains("portfolio-trigger")) {
    return;
  }
  if (e.key === "Enter" || e.key === " ") {
    e.preventDefault();
    openPortfolioModal(this);
  }
});
