'use strict';
// agate's global configuration options.

const options = {
    default_locale: 'en_US',
    horizontal_line_char: '-',
    vertical_line_char: '|',
    bar_char: '\u2591',
    printable_bar_char: ':',
    zero_line_char: '\u2593',
    printable_zero_line_char: '|',
    tick_char: '+',
    ellipsis_chars: '...',
    text_truncation_chars: '...',
    number_truncation_chars: '\u2026',
};

function getOption(key) {
    return options[key];
}

function setOption(key, value) {
    options[key] = value;
}

module.exports = { getOption, setOption };
