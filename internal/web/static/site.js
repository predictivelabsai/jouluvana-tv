document.querySelectorAll("#site-menu a").forEach(function (a) {
  a.addEventListener("click", function () {
    var menu = document.getElementById("site-menu");
    if (menu) menu.open = false;
  });
});
document.addEventListener("keydown", function (e) {
  if (e.key === "Escape") {
    var menu = document.getElementById("site-menu");
    if (menu) menu.open = false;
  }
});
