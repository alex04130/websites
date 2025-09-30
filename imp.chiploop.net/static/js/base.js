
function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms));
}
async function myFunction() {
  await sleep(200);
  nav.style.visibility = 'visible'
  nav.style.height = '7%'
  nav.style.opacity = 1
  main.style.visibility = 'visible'
  main.style.paddingTop = '7vh'
  main.style.opacity = 1
}

function anchorJump(which) {
  let id = "#" + which; // 给id加上井号
  // 给对应dom滚动到对应锚点，使之出现在视图中
  document.querySelector(id).scrollIntoView({
    behavior: "smooth", // 定义过渡动画 instant立刻跳过去 smooth平滑过渡过去
    block: "center", // 定义垂直滚动方向的对齐 start顶部（尽可能）  center中间（尽可能）  end（底部）
    inline: "center", // 定义水平滚动方向的对齐
  });
}
function toTop() {
  window.scrollTo({
    top: 0,
    behavior: 'smooth',
    block: "start",
    inline: "center",
  })
}