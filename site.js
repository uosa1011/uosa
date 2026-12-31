document.querySelectorAll('.nav-toggle').forEach(function (button) {
  button.addEventListener('click', function () {
    button.classList.toggle('active');
    var links = document.getElementById('navLinks');
    if (links) links.classList.toggle('show');
  });
});
document.querySelectorAll('.nav-links a').forEach(function (link) {
  link.addEventListener('click', function () {
    var links = document.getElementById('navLinks');
    if (links) links.classList.remove('show');
  });
});
document.querySelectorAll('.faq-item h3').forEach(function (heading) {
  heading.addEventListener('click', function () {
    heading.parentElement.classList.toggle('open');
  });
});

(function () {
  var nav = document.querySelector('.nav');
  if (!nav) return;
  function updateNav() {
    nav.classList.toggle('scrolled', window.scrollY > 24);
  }
  window.addEventListener('scroll', updateNav, {passive: true});
  updateNav();
}());
