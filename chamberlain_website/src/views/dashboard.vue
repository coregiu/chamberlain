<template>
  <div class="page classic-page">
    <header class="classic-hero panel">
      <div class="hero-copy">
        <span class="eyebrow">CLASSIC · 黄石公</span>
        <h1>素书</h1>
        <p class="hero-quote">夫道、德、仁、义、礼，五者一体也。</p>
        <p class="hero-desc">一部以道、德、仁、义、礼为纲的古典谋略典籍。六章短文，讲修身、用人、处世与理政的分寸。</p>
        <div class="hero-tags">
          <span class="chip">原始章</span>
          <span class="chip">正道章</span>
          <span class="chip">求人之志</span>
          <span class="chip">本德宗道</span>
          <span class="chip">遵义章</span>
          <span class="chip">安礼章</span>
        </div>
      </div>
      <div class="hero-mark" aria-hidden="true">素</div>
    </header>

    <div class="classic-layout">
      <aside class="classic-aside">
        <nav class="panel toc-panel" aria-label="素书章节目录">
          <span class="eyebrow">CONTENTS</span>
          <div class="toc-list">
            <a href="#chapter-1" class="toc-link" @click.prevent="scrollTo('chapter-1')">
              <span class="toc-no">01</span><span>原始章第一</span>
            </a>
            <a href="#chapter-2" class="toc-link" @click.prevent="scrollTo('chapter-2')">
              <span class="toc-no">02</span><span>正道章第二</span>
            </a>
            <a href="#chapter-3" class="toc-link" @click.prevent="scrollTo('chapter-3')">
              <span class="toc-no">03</span><span>求人之志章第三</span>
            </a>
            <a href="#chapter-4" class="toc-link" @click.prevent="scrollTo('chapter-4')">
              <span class="toc-no">04</span><span>本德宗道章第四</span>
            </a>
            <a href="#chapter-5" class="toc-link" @click.prevent="scrollTo('chapter-5')">
              <span class="toc-no">05</span><span>遵义章第五</span>
            </a>
            <a href="#chapter-6" class="toc-link" @click.prevent="scrollTo('chapter-6')">
              <span class="toc-no">06</span><span>安礼章第六</span>
            </a>
          </div>
        </nav>

        <div class="panel classic-note">
          <span class="eyebrow">NOTE</span>
          <p>“潜居抱道，以待其时。若时至而行，则能极人臣之位；得机而动，则能成绝代之功。”</p>
          <span class="note-source">—— 素书 · 原始章</span>
        </div>
      </aside>

      <article class="panel classic-article">
        <section id="chapter-1" class="chapter">
          <h2 class="chapter-title"><span class="chapter-no">01</span>原始章第一</h2>
          <div class="classic-text">
            <p>夫道、德、仁、义、礼，五者一体也。</p>
            <p>道者，人之所蹈，使万物不知其所由。</p>
            <p>德者，人之所得，使万物各得其所欲。</p>
            <p>仁者，人之所亲，有慈惠恻隐之心，以遂其生成。</p>
            <p>义者，人之所宜，赏善罚恶，以立功立事。</p>
            <p>礼者，人之所履，夙兴夜寐，以成人伦之序。</p>
            <p>夫欲为人之本，不可无一焉。</p>
            <p>贤人君子，明于盛衰之道，通乎成败之数，审乎治乱之势，达乎去就之理。</p>
            <p>故潜居抱道，以待其时。若时至而行，则能极人臣之位；得机而动，则能成绝代之功。</p>
            <p>如其不遇，没身而已。是以其道足高，而名重于后代。</p>
          </div>
        </section>

        <section id="chapter-2" class="chapter">
          <h2 class="chapter-title"><span class="chapter-no">02</span>正道章第二</h2>
          <div class="classic-text">
            <p>德足以怀远，信足以一异，义足以得众，才足以鉴古，明足以照下，此人之俊也！</p>
            <p>行足以为仪表，智足以决嫌疑，信可以使守约，廉可以使分财，此人之豪也！</p>
            <p>守职而不废，处义而不回，见嫌而不苟免，见利而不苟得，此人之杰也！</p>
          </div>
        </section>

        <section id="chapter-3" class="chapter">
          <h2 class="chapter-title"><span class="chapter-no">03</span>求人之志章第三</h2>
          <div class="classic-text">
            <p>绝嗜禁欲，所以除累。抑非损恶，所以禳过。贬酒阙色，所以无污。</p>
            <p>避嫌远疑，所以不误。博学切问，所以广知。高行微言，所以修身。</p>
            <p>恭俭谦约，所以自守。深计远虑，所以不穷。亲仁友直，所以扶颠。</p>
            <p>近恕笃行，所以接人。任材使能，所以济务。殚恶斥谗，所以止乱。</p>
            <p>推古验今，所以不惑。先揆后度，所以应卒。设变致权，所以解结。</p>
            <p>括囊顺会，所以无咎。橛橛梗梗，所以立功。孜孜淑淑，所以保终。</p>
          </div>
        </section>

        <section id="chapter-4" class="chapter">
          <h2 class="chapter-title"><span class="chapter-no">04</span>本德宗道章第四</h2>
          <div class="classic-text">
            <p>夫志心笃行之术。长莫长于博谋，安莫安于忍辱，先莫先于修德，</p>
            <p>乐莫乐于好善，神莫神于至诚，明莫明于体物，吉莫吉于知足，</p>
            <p>苦莫苦于多愿，悲莫悲于精散，病莫病于无常，短莫短于苟得，</p>
            <p>幽莫幽于贪鄙，孤莫孤于自恃，危莫危于任疑，败莫败于多私。</p>
          </div>
        </section>

        <section id="chapter-5" class="chapter">
          <h2 class="chapter-title"><span class="chapter-no">05</span>遵义章第五</h2>
          <div class="classic-text">
            <p>以明示下者暗，有过不知者蔽，迷而不返者惑，以言取怨者祸，</p>
            <p>令与心乖者废，后令谬前者毁，怒而无威者犯，好众辱人者殃，</p>
            <p>戮辱所任者危，慢其所敬者凶，貌合心离者孤，亲谗远忠者亡，</p>
            <p>近色远贤者昏，女谒公行者乱，私人以官者浮，凌下取胜者侵，</p>
            <p>名不胜实者耗。略己而责人者不治，自厚而薄人者弃废。</p>
            <p>以过弃功者损，群下外异者沦，既用不任者疏，行赏吝色者沮。</p>
            <p>多许少与者怨，既迎而拒者乖。薄施厚望者不报，贵而忘贱者不久。</p>
            <p>念旧怨而弃新功者凶，用人不正者殆，强用人者不畜，为人择官者乱，</p>
            <p>失其所强者弱，决策于不仁者险，阴计外泄者败，厚敛薄施者凋。</p>
            <p>战士贫游士富者衰；货赂公行者昧；闻善忽略，记过不忘者暴；</p>
            <p>所任不可信，所信不可任者浊。牧人以德者集，绳人以刑者散。</p>
            <p>小功不赏，则大功不立；小怨不赦，则大怨必生。</p>
            <p>赏不服人，罚不甘心者叛。赏及无功，罚及无罪者酷。</p>
            <p>听谗而美，闻谏而仇者亡。能有其有者安，贪人之有者残。</p>
          </div>
        </section>

        <section id="chapter-6" class="chapter">
          <h2 class="chapter-title"><span class="chapter-no">06</span>安礼章第六</h2>
          <div class="classic-text">
            <p>怨在不舍小过，患在不豫定谋。福在积善，祸在积恶。</p>
            <p>饥在贱农，寒在惰织。安在得人，危在失士。</p>
            <p>富在迎来，贫在弃时。上无常操，下多疑心。</p>
            <p>轻上生罪，侮下无亲。近臣不重，远臣轻之。</p>
            <p>自疑不信人，自信不疑人。枉士无正友，曲上无直下。</p>
            <p>危国无贤人，乱政无善人。爱人深者求贤急，乐得贤者养人厚。</p>
            <p>国将霸者士皆归，邦将亡者贤先避。</p>
            <p>地薄者大物不产，水浅者大鱼不游，树秃者大禽不栖，林疏者大兽不居。</p>
            <p>山峭者崩，泽满者溢。弃玉取石者盲，羊质虎皮者柔。</p>
            <p>衣不举领者倒，走不视地者颠。柱弱者屋坏，辅弱者国倾。</p>
            <p>足寒伤心，民怨伤国。山将崩者下先隳，国将衰者民先毙。</p>
            <p>根枯枝朽，民困国残。与覆车同轨者倾，与亡国同事者灭。</p>
            <p>见已失者慎将失，恶其迹者须避之。畏危者安，畏亡者存。</p>
            <p>夫人之所行，有道则吉，无道则凶。吉者百福所归；凶者百祸所攻。</p>
            <p>非其神圣，自然所钟。务善策者无恶事，无远虑者有近忧。</p>
            <p>同志相得，同仁相忧，同恶相党，同爱相求，同美相妒，同智相谋。</p>
            <p>同贵相害，同利相忌，同声相应，同气相感。</p>
            <p>同类相依，同义相亲，同难相济，同道相成，同艺相规，同巧相胜。</p>
            <p>此乃数之所得，不可与理违。释己而教人者逆，正己而化人者顺。</p>
            <p>逆者难从，顺者易行，难从则乱，易行则理。如此理身、理家、理国，可也！</p>
          </div>
        </section>
      </article>
    </div>
  </div>
</template>

<script>
export default {
  name: "Dashboard",
  data() {
    return {
      message: ""
    }
  },
  methods: {
    scrollTo(chapterId) {
      let target = document.getElementById(chapterId)
      if (target) {
        target.scrollIntoView({behavior: "smooth", block: "start"})
      }
    }
  }
}
</script>

<style scoped>
.classic-hero {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  overflow: hidden;
  padding: clamp(26px, 4.4vw, 48px);
  background:
    radial-gradient(760px 360px at 8% 0%, rgba(34, 211, 238, 0.14), transparent 62%),
    radial-gradient(620px 340px at 92% 108%, rgba(249, 115, 22, 0.08), transparent 60%),
    linear-gradient(180deg, rgba(11, 24, 40, 0.9), rgba(6, 14, 26, 0.84));
}

.hero-copy {
  position: relative;
  z-index: 2;
  min-width: 0;
}

.hero-copy h1 {
  margin: 10px 0 0;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", "Source Han Serif SC", serif;
  font-size: clamp(56px, 8vw, 92px);
  font-weight: 700;
  letter-spacing: 0.16em;
  line-height: 1;
  color: #f2fbff;
  text-shadow: 0 0 60px rgba(34, 211, 238, 0.18);
}

.hero-quote {
  margin: 18px 0 0;
  color: #cfe6f5;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", "Source Han Serif SC", serif;
  font-size: clamp(15px, 1.8vw, 19px);
  letter-spacing: 0.08em;
}

.hero-desc {
  max-width: 620px;
  margin: 12px 0 0;
  color: var(--muted);
  font-size: 12.5px;
  line-height: 1.75;
}

.hero-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 20px;
}

.hero-mark {
  position: absolute;
  right: clamp(20px, 4vw, 54px);
  top: 50%;
  transform: translateY(-50%);
  color: rgba(34, 211, 238, 0.07);
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", "Source Han Serif SC", serif;
  font-size: clamp(150px, 20vw, 260px);
  font-weight: 700;
  line-height: 1;
  pointer-events: none;
  user-select: none;
}

.classic-layout {
  display: grid;
  grid-template-columns: 252px minmax(0, 1fr);
  gap: 16px;
  align-items: start;
}

.classic-aside {
  position: sticky;
  top: 88px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.toc-panel {
  padding: 18px 16px;
}

.toc-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 11px;
}

.toc-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 9px;
  border: 1px solid transparent;
  border-radius: 8px;
  color: var(--muted);
  font-size: 12px;
  transition: color 0.18s ease, background 0.18s ease, border-color 0.18s ease;
}

.toc-link:hover {
  color: var(--text);
  border-color: rgba(34, 211, 238, 0.18);
  background: rgba(34, 211, 238, 0.06);
}

.toc-no {
  color: var(--cyan);
  font-family: var(--mono);
  font-size: 9px;
  letter-spacing: 0.08em;
}

.classic-note {
  padding: 18px 16px;
  border-left: 2px solid rgba(34, 211, 238, 0.34);
}

.classic-note p {
  margin: 10px 0 0;
  color: #a9c9df;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", "Source Han Serif SC", serif;
  font-size: 12.5px;
  line-height: 1.9;
}

.note-source {
  display: block;
  margin-top: 10px;
  color: var(--dim);
  font-family: var(--mono);
  font-size: 9px;
  letter-spacing: 0.06em;
}

.classic-article {
  padding: clamp(24px, 4vw, 48px);
}

.chapter {
  scroll-margin-top: 100px;
}

.chapter + .chapter {
  margin-top: 36px;
  padding-top: 32px;
  border-top: 1px solid rgba(125, 211, 252, 0.09);
}

.chapter-title {
  display: flex;
  align-items: baseline;
  gap: 13px;
  margin: 0 0 18px;
  color: #eafaff;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", "Source Han Serif SC", serif;
  font-size: clamp(19px, 2vw, 23px);
  letter-spacing: 0.06em;
}

.chapter-no {
  color: var(--cyan);
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: 0.18em;
}

.classic-text p {
  margin: 0 0 12px;
  color: #b9cbe0;
  font-family: "Songti SC", "STSong", "SimSun", "Noto Serif CJK SC", "Source Han Serif SC", serif;
  font-size: 15px;
  line-height: 2.05;
  letter-spacing: 0.04em;
}

.classic-text p:last-child {
  margin-bottom: 0;
}

@media (max-width: 960px) {
  .classic-layout {
    grid-template-columns: 1fr;
  }

  .classic-aside {
    position: static;
    display: grid;
    grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
    align-items: start;
  }
}

@media (max-width: 620px) {
  .classic-aside {
    grid-template-columns: 1fr;
  }

  .classic-note {
    display: none;
  }

  .hero-mark {
    right: -10px;
    opacity: 0.7;
  }

  .classic-article {
    padding: 22px 18px;
  }

  .classic-text p {
    font-size: 14.5px;
    line-height: 1.95;
  }
}
</style>
