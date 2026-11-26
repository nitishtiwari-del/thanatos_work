import React, { Component } from 'react';
import PropTypes from 'prop-types';

import { ScatterPlotWrapper } from '@britecharts/wrappers';

class ScatterPlot extends Component {
    static propTypes = {
        /**
         * Internally used, do not overwrite.
         */
        data: PropTypes.arrayOf(PropTypes.any),

        /**
         * Gets or Sets the duration of the animation
         */
        animationDuration: PropTypes.number,

        /**
         * Gets or Sets the circles opacity value of the chart
         */
        circleOpacity: PropTypes.number,

        /**
         * Gets or Sets each circle's border opacity value of the chart
         */
        circleStrokeOpacity: PropTypes.number,

        /**
         * Gets or Sets each circle's border width value of the chart
         */
        circleStrokeWidth: PropTypes.number,

        /**
         * Current colorMap or Chart module to chain calls
         */
        colorMap: PropTypes.object,

        /**
         * Gets or Sets the colorSchema of the chart
         */
        colorSchema: PropTypes.arrayOf(PropTypes.string),

        /**
         * Gets or Sets whether the chart supports zoom controls
         */
        enableZoom: PropTypes.bool,

        /**
         * Gets or Sets the grid mode: 'vertical', 'horizontal' or 'full'
         */
        grid: PropTypes.string,

        /**
         * Gets or Sets the hasCrossHairs status
         */
        hasCrossHairs: PropTypes.bool,

        /**
         * Gets or Sets the hasHollowCircles value of the chart area
         */
        hasHollowCircles: PropTypes.bool,

        /**
         * Gets or Sets the hasTrendline value of the chart area
         */
        hasTrendline: PropTypes.bool,

        /**
         * Gets or Sets the height of the chart
         */
        height: PropTypes.number,

        /**
         * Sets a custom distance between the legend values and both axes
         */
        highlightTextLegendOffset: PropTypes.number,

        /**
         * Gets or Sets the isAnimated property of the chart, making it to
         * animate when render. By default this is 'false'
         */
        isAnimated: PropTypes.bool,

        /**
         * Current loading state flag or Chart module to chain calls
         */
        isLoading: PropTypes.bool,

        /**
         * Gets or Sets the margin of the chart
         */
        margin: PropTypes.shape({
            top: PropTypes.number,
            bottom: PropTypes.number,
            left: PropTypes.number,
            right: PropTypes.number,
        }),

        /**
         * Gets or Sets the maximum area of the circles of the chart
         */
        maxCircleArea: PropTypes.number,

        /**
         * Gets or Sets the number format of the chart
         */
        numberFormat: PropTypes.string,

        /**
         * Current locale object or Chart module to chain calls
         */
        valueLocale: PropTypes.object,

        /**
         * Gets or Sets the width of the chart
         */
        width: PropTypes.number,

        /**
         * Exposes the ability to set the format of the x axis values
         */
        xAxisFormat: PropTypes.string,

        /**
         * Exposes the ability to set the formatter of the x axis values
         */
        xAxisFormatType: PropTypes.string,

        /**
         * Label or Chart module to chain calls
         */
        xAxisLabel: PropTypes.string,

        /**
         * Gets or Sets the offset of the xAxisLabel on the chart
         */
        xAxisLabelOffset: PropTypes.number,

        /**
         * Gets or Sets the number of ticks of the x axis on the chart
         */
        xTicks: PropTypes.number,

        /**
         * Exposes the ability to set the format of the y axis values
         */
        yAxisFormat: PropTypes.string,

        /**
         * Label or Chart module to chain calls
         */
        yAxisLabel: PropTypes.string,

        /**
         * Gets or Sets the offset of the yAxisLabel on the chart
         */
        yAxisLabelOffset: PropTypes.number,

        /**
         * Gets or Sets the number of vertical ticks on the chart
         */
        yTicks: PropTypes.number,

        customMouseOver: PropTypes.func,
        customMouseMove: PropTypes.func,
        customMouseOut: PropTypes.func,
        customClick: PropTypes.func,

        /**
         * Internally used, do not overwrite.
         *
         * @ignore
         */
        chart: PropTypes.object,

        /**
         * Internally used, do not overwrite.
         *
         * @ignore
         */
        createTooltip: PropTypes.func,
    };

    static defaultProps = {
        chart: ScatterPlotWrapper,
        createTooltip: () => null,
    };

    constructor(props) {
        super(props);

        this.setRef = this.setRef.bind(this);
    }

    componentDidMount() {
        const { data } = this.props;

        if (data !== null) {
            this.createChart();
        }
    }

    componentDidUpdate() {
        const { createTooltip } = this.props;

        if (!this.chart) {
            this.createChart();
        } else {
            this.updateChart();
            createTooltip();
        }
    }

    componentWillUnmount() {
        const { chart } = this.props;

        chart.destroy(this.rootNode);
    }

    /**
     * We want to remove the chart and data from the props in order to have a configuration object
     * @return {Object} Configuration object for the chart
     */
    getChartConfiguration() {
        const configuration = { ...this.props };

        delete configuration.data;
        delete configuration.chart;
        delete configuration.createTooltip;

        return configuration;
    }

    setRef(componentNode) {
        this.rootNode = componentNode;
    }

    createChart() {
        const { chart, data } = this.props;

        this.chart = chart.create(
            this.rootNode,
            data,
            this.getChartConfiguration()
        );
    }

    updateChart() {
        const { chart, data } = this.props;

        chart.update(
            this.rootNode,
            data,
            this.getChartConfiguration(),
            this.chart
        );
    }

    render() {
        return <div className="scatter-plot-container" ref={this.setRef} />;
    }
}

export default ScatterPlot;
