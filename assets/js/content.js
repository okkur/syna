const sidebarContents = document.querySelectorAll('.content-sidebar .sticky-top .content-sidebar-body');

if (sidebarContents.length > 0) {
  const entries = Array.from(sidebarContents).map((sidebarContent) => {
    const parent = sidebarContent.parentElement;
    return {
      parent,
      basePaddingTop: parseInt(getComputedStyle(parent).paddingTop, 10) || 0,
    };
  });

  const desktopMQ = window.matchMedia ? window.matchMedia('(min-width: 768px)') : null;
  const updateSidebarStickyPadding = () => {
    if (desktopMQ && !desktopMQ.matches) {
      entries.forEach(({ parent }) => {
        parent.style.removeProperty('padding-top');
      });
      return;
    }
    const headerHeight = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--header-height'), 10) || 0;
    entries.forEach(({ parent, basePaddingTop }) => {
      const sidebarTop = parent.getBoundingClientRect().top;
      const extraPadding = sidebarTop <= headerHeight ? headerHeight : 0;
      parent.style.setProperty('padding-top', extraPadding + basePaddingTop + 'px', 'important');
    });
  };

  document.addEventListener('scroll', updateSidebarStickyPadding, { passive: true });
  window.addEventListener('resize', updateSidebarStickyPadding);
  window.addEventListener('load', updateSidebarStickyPadding);
  updateSidebarStickyPadding();
}
