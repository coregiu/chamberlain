<template>
  <div class="page">
    <header class="page-head">
      <div class="page-head-main">
        <span class="eyebrow">FINANCE · ANALYTICS</span>
        <h1 class="page-title">收入分析</h1>
        <p class="page-desc">从年度构成、月度变化与长期趋势三个维度观察收入结构。</p>
      </div>
      <div class="page-actions">
        <span class="toolbar-label">统计年度</span>
        <Dropdown v-model="currentYearObject" :options="yearOptions" optionLabel="name"
                  :placeholder="currentYearObject ? currentYearObject.name : currentYear + '年'"
                  @change="changeYear"/>
      </div>
    </header>

    <div class="analysis-grid">
      <section class="panel chart-panel">
        <div class="panel-head composition-head">
          <div>
            <span class="eyebrow">ANNUAL MIX</span>
            <h2>年度收入构成</h2>
          </div>
          <div class="composition-totals">
            <span class="composition-figure">
              <span>总收入</span><b>¥ {{ formatTotal(currentYearTotalInput) }}</b>
            </span>
            <span class="composition-figure">
              <span>税后收入</span><b>¥ {{ formatTotal(currentYearActualInput) }}</b>
            </span>
          </div>
        </div>
        <div class="chart-stage">
          <Chart type="pie" :data="yearTypeStatisticsData" :options="pieOptions"/>
        </div>
      </section>

      <section class="panel chart-panel">
        <div class="panel-head">
          <div>
            <span class="eyebrow">MONTHLY BREAKDOWN</span>
            <h2>月度收入走势</h2>
          </div>
          <div class="panel-meta">{{ currentYearObject ? currentYearObject.name : currentYear + "年" }}</div>
        </div>
        <div class="chart-stage">
          <Chart type="bar" :data="yearMonthStatisticsData" :options="cartesianOptions"/>
        </div>
      </section>

      <section class="panel chart-panel chart-wide">
        <div class="panel-head">
          <div>
            <span class="eyebrow">YEARLY TREND</span>
            <h2>年度收入趋势</h2>
          </div>
          <div class="panel-meta">ALL YEARS · CNY</div>
        </div>
        <div class="chart-stage">
          <Chart type="line" :data="yearsTrendingData" :options="cartesianOptions"/>
        </div>
      </section>
    </div>
  </div>
</template>

<script>
import InputService from '../api/input_mgmt.ts';

const CHART_FONT = "'Inter', 'PingFang SC', 'Microsoft YaHei', system-ui, sans-serif"

export default {
  name: "input_analysis",
  data() {
    return {
      currentYear: new Date().getFullYear(),
      currentYearObject: null,
      yearOptions: [],
      yearsTrendingData: {},
      yearMonthStatisticsData: {},
      yearTypeStatisticsData: {},
      currentYearTotalInput: 0.0,
      currentYearActualInput: 0.0,
      pieOptions: {
        responsive: true,
        maintainAspectRatio: false,
        layout: {padding: 8},
        plugins: {
          legend: {
            position: "bottom",
            labels: {
              color: "#9fb8cf",
              usePointStyle: true,
              pointStyle: "circle",
              boxWidth: 8,
              boxHeight: 8,
              padding: 16,
              font: {family: CHART_FONT, size: 11}
            }
          },
          tooltip: {
            backgroundColor: "rgba(8, 19, 33, 0.96)",
            borderColor: "rgba(34, 211, 238, 0.35)",
            borderWidth: 1,
            titleColor: "#e6f3ff",
            bodyColor: "#b9cbe0",
            padding: 10,
            callbacks: {
              label: function (context) {
                return " " + context.label + ": " + context.parsed + " 元"
              }
            }
          }
        }
      },
      cartesianOptions: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: {mode: "index", intersect: false},
        plugins: {
          legend: {
            position: "top",
            align: "end",
            labels: {
              color: "#9fb8cf",
              usePointStyle: true,
              pointStyle: "circle",
              boxWidth: 8,
              boxHeight: 8,
              padding: 14,
              font: {family: CHART_FONT, size: 11}
            }
          },
          tooltip: {
            backgroundColor: "rgba(8, 19, 33, 0.96)",
            borderColor: "rgba(34, 211, 238, 0.35)",
            borderWidth: 1,
            titleColor: "#e6f3ff",
            bodyColor: "#b9cbe0",
            padding: 10,
            callbacks: {
              label: function (context) {
                return " " + context.dataset.label + ": " + context.parsed.y + " 元"
              }
            }
          }
        },
        scales: {
          x: {
            grid: {color: "rgba(125, 211, 252, 0.07)"},
            ticks: {color: "#7d93aa", font: {family: CHART_FONT, size: 10}}
          },
          y: {
            beginAtZero: true,
            grid: {color: "rgba(125, 211, 252, 0.08)"},
            ticks: {color: "#7d93aa", font: {family: CHART_FONT, size: 10}}
          }
        }
      }
    }
  },
  inputService: null,
  created() {
    this.inputService = new InputService();
    this.getYearsTrending()
    this.getYearMonthStatistics()
    this.getYearTypeStatistics()
    this.currentYearObject = {"name": this.currentYear + "年", "code": String(this.currentYear)}
  },
  methods: {
    getYearsTrending() {
      this.inputService.getYearsTrendingData().then(queryData => {
        let labels = []
        let allInputData = []
        let actualData = []
        let taxData = []
        let tmpYearOptions = []
        queryData.forEach(function (aYearData) {
          let yearDisplay = aYearData.Year + "年"
          labels.push(yearDisplay)
          allInputData.push(aYearData.AllInput)
          actualData.push(aYearData.Actual)
          taxData.push(aYearData.Tax)
          tmpYearOptions.push({"name": yearDisplay, "code": String(aYearData.Year)})
        })

        let datasets = [{
          label: '税前总收入',
          fill: false,
          borderColor: '#22d3ee',
          backgroundColor: 'rgba(34, 211, 238, 0.12)',
          pointBackgroundColor: '#22d3ee',
          pointBorderColor: '#050914',
          pointRadius: 3,
          borderWidth: 2,
          tension: 0.35,
          data: allInputData
        }, {
          label: '税后总收入',
          fill: false,
          borderColor: '#34d399',
          backgroundColor: 'rgba(52, 211, 153, 0.12)',
          pointBackgroundColor: '#34d399',
          pointBorderColor: '#050914',
          pointRadius: 3,
          borderWidth: 2,
          tension: 0.35,
          data: actualData
        }, {
          label: '纳税总额',
          fill: false,
          borderColor: '#f59e0b',
          backgroundColor: 'rgba(245, 158, 11, 0.12)',
          pointBackgroundColor: '#f59e0b',
          pointBorderColor: '#050914',
          pointRadius: 3,
          borderWidth: 2,
          tension: 0.35,
          data: taxData
        }]
        this.yearOptions = tmpYearOptions
        this.yearOptions.sort(function(a, b) {
          return b.code - a.code
        })
        this.yearsTrendingData = {"labels": labels, "datasets": datasets}
      })
    },
    getYearTypeStatistics() {
      this.inputService.getYearTypeStatisticsData(this.currentYear).then(queryData => {
        let labels = []
        let displayData = []
        let sumInput = 0.0
        let sumActual = 0.0
        queryData.forEach(function (aTypeData) {
          labels.push(aTypeData.Type)
          displayData.push(aTypeData.AllInput)
          sumInput += Number(aTypeData.AllInput) || 0
          sumActual += Number(aTypeData.Actual) || 0
        })

        this.currentYearTotalInput = sumInput
        this.currentYearActualInput = sumActual

        this.yearTypeStatisticsData = {
          "labels": labels, "datasets": [{
            data: displayData,
            borderColor: "rgba(5, 9, 20, 0.9)",
            borderWidth: 2,
            backgroundColor: [
              "#22d3ee",
              "#34d399",
              "#f59e0b",
              "#818cf8"
            ],
            hoverBackgroundColor: [
              "#67e8f9",
              "#6ee7b7",
              "#fbbf24",
              "#a5b4fc"
            ]
          }
          ]
        }
      })
    },
    getYearMonthStatistics() {
      this.inputService.getYearMonthStatisticsData(this.currentYear).then(queryData => {
        let labels = []
        let allInputData = []
        let actualData = []
        let taxData = []
        queryData.forEach(function (aMonthData) {
          labels.push(aMonthData.Month + "月")
          allInputData.push(aMonthData.AllInput)
          actualData.push(aMonthData.Actual)
          taxData.push(aMonthData.Tax)
        })

        let datasets = [{
          label: '税前总收入',
          backgroundColor: '#22d3ee',
          hoverBackgroundColor: '#67e8f9',
          borderRadius: 5,
          maxBarThickness: 26,
          data: allInputData
        }, {
          label: '税后总收入',
          backgroundColor: '#34d399',
          hoverBackgroundColor: '#6ee7b7',
          borderRadius: 5,
          maxBarThickness: 26,
          data: actualData
        }, {
          label: '纳税总额',
          backgroundColor: '#f59e0b',
          hoverBackgroundColor: '#fbbf24',
          borderRadius: 5,
          maxBarThickness: 26,
          data: taxData
        }]
        this.yearMonthStatisticsData = {"labels": labels, "datasets": datasets}
      })
    },
    formatTotal(value) {
      return Number(value || 0).toLocaleString("zh-CN", {maximumFractionDigits: 2})
    },
    changeYear() {
      this.currentYear = this.currentYearObject.code
      this.getYearMonthStatistics()
      this.getYearTypeStatistics()
    }
  }
}
</script>

<style scoped>
.analysis-grid {
  display: grid;
  grid-template-columns: minmax(300px, 0.72fr) minmax(0, 1.28fr);
  gap: 16px;
}

.chart-panel {
  overflow: hidden;
}

.chart-wide {
  grid-column: 1 / -1;
}

.chart-stage {
  position: relative;
  height: 336px;
  padding: 14px 16px 16px;
}

.chart-wide .chart-stage {
  height: 320px;
}

.chart-stage :deep(.p-chart) {
  position: relative !important;
  inset: auto !important;
  width: 100% !important;
  height: 100% !important;
}

.chart-stage :deep(canvas) {
  width: 100% !important;
  height: 100% !important;
}

.composition-head {
  align-items: flex-start;
  flex-wrap: wrap;
}

.composition-totals {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.composition-figure {
  display: inline-flex;
  align-items: baseline;
  gap: 7px;
  white-space: nowrap;
}

.composition-figure > span {
  color: var(--dim);
  font-size: 9px;
  letter-spacing: 0.08em;
}

.composition-figure > b {
  color: #eafaff;
  font-family: var(--mono);
  font-size: 13px;
  font-weight: 700;
  letter-spacing: -0.01em;
}

@media (max-width: 900px) {
  .analysis-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .chart-wide {
    grid-column: auto;
  }

  .chart-stage,
  .chart-wide .chart-stage {
    height: 300px;
  }
}

@media (max-width: 560px) {
  .composition-totals {
    flex-direction: row;
    align-items: center;
    gap: 12px;
  }

  .chart-stage,
  .chart-wide .chart-stage {
    height: 260px;
    padding: 10px;
  }

  .chart-stage :deep(.p-chart) {
    inset: auto !important;
  }
}
</style>
