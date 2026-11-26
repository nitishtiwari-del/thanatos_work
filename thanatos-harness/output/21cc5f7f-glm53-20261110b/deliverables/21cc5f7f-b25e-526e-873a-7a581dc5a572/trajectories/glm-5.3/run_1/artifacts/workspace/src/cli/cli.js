// The command-line interface definition of `pastel`, ported from the original
// `src/cli/cli.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Arg, ArgAction, Command } from './clap.js';

/** The sort orders accepted by `list` and `sort-by`. */
export const SORT_OPTIONS = ['brightness', 'luminance', 'hue', 'chroma', 'random'];

/** The default sort order. */
export const DEFAULT_SORT_ORDER = 'hue';

/** The color formats accepted by `format`. */
export const FORMAT_OPTIONS = [
  'rgb',
  'rgb-float',
  'rgb-r',
  'rgb-g',
  'rgb-b',
  'hex',
  'hsl',
  'hsl-hue',
  'hsl-saturation',
  'hsl-lightness',
  'hsv',
  'hsv-hue',
  'hsv-saturation',
  'hsv-value',
  'lch',
  'lch-lightness',
  'lch-chroma',
  'lch-hue',
  'oklch',
  'oklch-lightness',
  'oklch-chroma',
  'oklch-hue',
  'lab',
  'lab-a',
  'lab-b',
  'oklab',
  'oklab-l',
  'oklab-a',
  'oklab-b',
  'luminance',
  'brightness',
  'ansi-8bit',
  'ansi-24bit',
  'ansi-8bit-value',
  'ansi-8bit-escapecode',
  'ansi-24bit-escapecode',
  'cmyk',
  'name',
];

/** The properties accepted by `set`. */
export const SET_PROPERTY_OPTIONS = [
  'lightness',
  'hue',
  'chroma',
  'lab-a',
  'lab-b',
  'oklab-l',
  'oklab-a',
  'oklab-b',
  'red',
  'green',
  'blue',
  'hsl-hue',
  'hsl-saturation',
  'hsl-lightness',
  'alpha',
];

/** The colorblindness types accepted by `colorblind`. */
export const COLORBLIND_TYPE_OPTIONS = ['prot', 'deuter', 'trit'];

/** The colorspaces accepted by `mix` and `gradient`. */
export const COLORSPACE_OPTIONS = ['Lab', 'LCh', 'RGB', 'HSL', 'OkLab'];

/** The distance metrics accepted by `distinct`. */
export const METRIC_OPTIONS = ['CIEDE2000', 'CIE76'];

/** The randomization strategies accepted by `random`. */
export const STRATEGY_OPTIONS = ['vivid', 'rgb', 'gray', 'lch_hue'];

/** The color modes accepted by `--color-mode`. */
export const COLOR_MODE_OPTIONS = ['24bit', '8bit', 'off', 'auto'];

/** The external color picker tools. */
export const COLOR_PICKER_TOOL_NAMES = [
  'gpick',
  'xcolor',
  'wcolor',
  'grabc',
  'colorpicker',
  'chameleon',
  'kcolorchooser',
  'zenity',
  'yad',
  'hyprpicker',
  'gdbus',
];

/** The help text of the color argument, shared by many subcommands. */
export const COLOR_ARG_HELP = `Colors can be specified in many different formats, such as #RRGGBB, RRGGBB, #RGB, 'rgb(…, …, …)', 'hsl(…, …, …)', 'gray(…)' or simply by the name of the color. The identifier '-' can be used to read a single color from standard input. Also, the special identifier 'pick' can be used to run an external color picker to choose a color. If no color argument is specified, colors will be read from standard input.
Examples (all of these specify the same color):
  - lightslategray
  - '#778899'
  - 778899
  - 789
  - 'rgb(119, 136, 153)'
  - '119,136,153'
  - 'hsl(210, 14.3%, 53.3%)'
Alpha transparency is also supported:
  - '#77889980'
  - 'rgba(119, 136, 153, 0.5)'
  - 'hsla(210, 14.3%, 53.3%, 50%)'`;

/** The help text of the randomization strategy argument. */
export const STRATEGY_HELP = `Randomization strategy:
   vivid:    random hue, limited saturation and lightness values
   rgb:      samples uniformly in RGB space
   gray:     random gray tone (uniform)
   lch_hue:  random hue, fixed lightness and chroma

Default strategy: 'vivid'
`;

/**
 * The color argument, shared by many subcommands.
 *
 * @returns {Arg}
 */
function colorArg() {
  return new Arg('color')
    .helpText(COLOR_ARG_HELP)
    .actionIs(ArgAction.Append)
    .isMultiple();
}

/**
 * The colorspace argument, shared by `mix` and `gradient`.
 *
 * @returns {Arg}
 */
function colorspaceArg() {
  return new Arg('colorspace')
    .long('colorspace')
    .short('s')
    .value_name('name')
    .helpText('The colorspace in which to interpolate')
    .possible(COLORSPACE_OPTIONS)
    .ignore_case()
    .default('Lab');
}

/**
 * Build the command-line interface of `pastel`.
 *
 * @returns {Command}
 */
export function buildCli() {
  const helpCommand = new Command('help')
    .aboutText('Print this message or the help of the given subcommand(s)')
    .arg(new Arg('subcommand').value_name('COMMAND').helpText('Print help for the subcommand(s)').actionIs(ArgAction.Append).isMultiple());
  helpCommand.isHelpCommand = true;

  return (
    new Command('pastel')
      .aboutText('A command-line tool to generate, analyze, convert and manipulate colors')
      .allowNegativeNumbersSet()
      .nextDisplayOrderNone()
      .requiresSubcommand()
      .subcommand(
        new Command('color')
          .alias('colour')
          .alias('take')
          .alias('show')
          .alias('display')
          .aboutText('Display information about the given color')
          .longAboutText(
            'Show and display some information about the given color(s).\n\nExample:\n  pastel color 556270 4ecdc4 c7f484 ff6b6b c44d58',
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('list')
          .aboutText('Show a list of available color names')
          .arg(
            new Arg('sort-order')
              .short('s')
              .long('sort')
              .helpText('Sort order')
              .possible(SORT_OPTIONS)
              .default(DEFAULT_SORT_ORDER),
          ),
      )
      .subcommand(
        new Command('random')
          .aboutText('Generate a list of random colors')
          .longAboutText(
            "Generate a list of random colors.\n\nExample:\n  pastel random -n 20 --strategy lch_hue",
          )
          .arg(
            new Arg('strategy')
              .long('strategy')
              .short('s')
              .helpText(STRATEGY_HELP)
              .possible(STRATEGY_OPTIONS)
              .hideDefault()
              .hidePossible()
              .default('vivid'),
          )
          .arg(
            new Arg('number')
              .long('number')
              .short('n')
              .helpText('Number of colors to generate')
              .actionIs(ArgAction.Set)
              .default('10')
              .value_name('count'),
          ),
      )
      .subcommand(
        new Command('distinct')
          .aboutText('Generate a set of visually distinct colors')
          .longAboutText(
            'Generate a set of visually distinct colors by maximizing the perceived color difference between pairs of colors.\n\nThe default parameters for the optimization procedure (simulated annealing) should work fine for up to 10-20 colors.',
          )
          .arg(
            new Arg('number')
              .helpText('Number of distinct colors in the set')
              .actionIs(ArgAction.Set)
              .default('10')
              .value_name('count'),
          )
          .arg(
            new Arg('metric')
              .long('metric')
              .short('m')
              .helpText(
                'Distance metric to compute mutual color distances. The CIEDE2000 is more accurate, but also much slower.',
              )
              .actionIs(ArgAction.Set)
              .possible(METRIC_OPTIONS)
              .value_name('name')
              .default('CIE76'),
          )
          .arg(
            new Arg('print-minimal-distance')
              .long('print-minimal-distance')
              .actionIs(ArgAction.SetTrue)
              .helpText('Only show the optimized minimal distance')
              .isHidden(),
          )
          .arg(
            new Arg('verbose')
              .long('verbose')
              .short('v')
              .actionIs(ArgAction.SetTrue)
              .helpText('Print simulation output to STDERR'),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('sort-by')
          .aboutText('Sort colors by the given property')
          .longAboutText(
            'Sort a list of colors by the given property.\n\nExample:\n  pastel random -n 20 | pastel sort-by hue | pastel format hex',
          )
          .alias('sort')
          .arg(
            new Arg('sort-order')
              .helpText('Sort order')
              .possible(SORT_OPTIONS)
              .default(DEFAULT_SORT_ORDER),
          )
          .arg(
            new Arg('reverse')
              .long('reverse')
              .short('r')
              .actionIs(ArgAction.SetTrue)
              .helpText('Reverse the sort order'),
          )
          .arg(
            new Arg('unique')
              .long('unique')
              .short('u')
              .actionIs(ArgAction.SetTrue)
              .helpText('Remove duplicate colors (equality is determined via RGB values)'),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('pick')
          .aboutText('Interactively pick a color from the screen (pipette)')
          .longAboutText(
            'Print a spectrum of colors to choose from. This command requires an external color picker tool to be installed.\n\nSupported tools:\n  - gpick (https://github.com/thezbyg/gpick)\n  - xcolor (https://github.com/Soft/xcolor)\n  - wcolor (https://github.com/Elvyria/wcolor)\n  - grabc (https://www.muquit.com/muquit/software/grabc/grabc.html)\n  - colorpicker (https://github.com/Jack12816/colorpicker)\n  - chameleon (https://github.com/seebye/chameleon)\n  - KColorChooser (https://kde.org/applications/graphics/org.kde.kcolorchooser)\n  - zenity (https://wiki.gnome.org/Projects/Zenity)\n  - yad (https://github.com/v1cont/yad)\n  - hyprpicker (https://github.com/hyprwm/hyprpicker)\n  - macOS built-in color picker',
          )
          .arg(new Arg('count').helpText('Number of colors to pick').default('1')),
      )
      .subcommand(
        new Command('format')
          .aboutText('Convert a color to the given format')
          .longAboutText(
            'Convert the given color(s) to a specific format.\n\nExample:\n  pastel random -n 20 | pastel format rgb',
          )
          .arg(
            new Arg('type')
              .helpText(
                "Output format type. Note that the 'ansi-*-escapecode' formats print ansi escape sequences to the terminal that will not be visible unless something else is printed in addition.",
              )
              .possible(FORMAT_OPTIONS)
              .ignore_case()
              .default('hex'),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('paint')
          .aboutText('Print colored text using ANSI escape sequences')
          .arg(
            new Arg('color')
              .helpText("The foreground color. Use '-' to read the color from STDIN.")
              .isRequired(),
          )
          .arg(
            new Arg('text')
              .helpText(
                'The text to be printed in color. If no argument is given, the input is read from STDIN.',
              )
              .actionIs(ArgAction.Append)
              .isMultiple(),
          )
          .arg(
            new Arg('on')
              .short('o')
              .long('on')
              .helpText('Use the specified background color')
              .actionIs(ArgAction.Set)
              .value_name('bg-color'),
          )
          .arg(
            new Arg('bold')
              .short('b')
              .long('bold')
              .actionIs(ArgAction.SetTrue)
              .helpText('Print the text in bold face'),
          )
          .arg(
            new Arg('italic')
              .short('i')
              .long('italic')
              .actionIs(ArgAction.SetTrue)
              .helpText('Print the text in italic font'),
          )
          .arg(
            new Arg('underline')
              .short('u')
              .long('underline')
              .actionIs(ArgAction.SetTrue)
              .helpText('Draw a line below the text'),
          )
          .arg(
            new Arg('no-newline')
              .short('n')
              .long('no-newline')
              .actionIs(ArgAction.SetTrue)
              .helpText('Do not print a trailing newline character'),
          ),
      )
      .subcommand(
        new Command('gradient')
          .aboutText('Generate an interpolating sequence of colors')
          .longAboutText(
            'Generate a sequence of colors that interpolates between the specified colors.\nThe interpolation is performed in the specified color space.\n\nExample:\n  pastel gradient --colorspace=HSL ffffcc fd8d3c\n  pastel gradient 555ee4 white d84341 -n 15',
          )
          .arg(
            new Arg('color')
              .value_name('color')
              .helpText('Color stops in the color gradient')
              .actionIs(ArgAction.Append)
              .isMultiple()
              .isRequired(),
          )
          .arg(
            new Arg('number')
              .long('number')
              .short('n')
              .helpText('Number of colors to generate')
              .actionIs(ArgAction.Set)
              .default('10')
              .value_name('count'),
          )
          .arg(colorspaceArg()),
      )
      .subcommand(
        new Command('mix')
          .aboutText('Mix two colors in the given colorspace')
          .longAboutText(
            'Create new colors by interpolating between two colors in the given colorspace.\n\nExample:\n  pastel mix --colorspace=RGB red blue',
          )
          .arg(colorspaceArg())
          .arg(
            new Arg('fraction')
              .long('fraction')
              .short('f')
              .helpText('The number between 0.0 and 1.0 determining how much to mix in from the base color.')
              .actionIs(ArgAction.Set)
              .default('0.5'),
          )
          .arg(
            new Arg('base')
              .value_name('color')
              .helpText('The base color which will be mixed with the other colors')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('colorblind')
          .aboutText('Simulate a color under a certain colorblindness profile')
          .longAboutText(
            "Convert the given color to how it would look to a person with protanopia, deuteranopia, or tritanopia \n\nExample:\n  pastel distinct 3 | pastel colorblind deuter",
          )
          .arg(
            new Arg('type')
              .helpText(
                'The type of colorblindness that should be simulated (protanopia, deuteranopia, tritanopia)',
              )
              .possible(COLORBLIND_TYPE_OPTIONS)
              .ignore_case()
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('set')
          .aboutText('Set a color property to a specific value')
          .longAboutText(
            'Set the given property to a specific value\nExample:\n  pastel random | pastel set luminance 0.9',
          )
          .arg(
            new Arg('property')
              .helpText('The property that should be changed')
              .possible(SET_PROPERTY_OPTIONS)
              .ignore_case()
              .isRequired(),
          )
          .arg(
            new Arg('value')
              .helpText('The new numerical value of the property')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('saturate')
          .longAboutText(
            'Increase the saturation of a color by adding a certain amount to the HSL saturation channel. If the amount is negative, the color will be desaturated instead.',
          )
          .aboutText('Increase color saturation by a specified amount')
          .arg(
            new Arg('amount')
              .helpText('Amount of saturation to add (number between 0.0 and 1.0)')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('desaturate')
          .longAboutText(
            'Decrease the saturation of a color by subtracting a certain amount from the HSL saturation channel. If the amount is negative, the color will be saturated instead.',
          )
          .aboutText('Decrease color saturation by a specified amount')
          .arg(
            new Arg('amount')
              .helpText('Amount of saturation to subtract (number between 0.0 and 1.0)')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('lighten')
          .longAboutText(
            'Lighten a color by adding a certain amount to the HSL lightness channel. If the amount is negative, the color will be darkened.',
          )
          .aboutText('Lighten color by a specified amount')
          .arg(
            new Arg('amount')
              .helpText('Amount of lightness to add (number between 0.0 and 1.0)')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('darken')
          .longAboutText(
            'Darken a color by subtracting a certain amount from the lightness channel. If the amount is negative, the color will be lightened.',
          )
          .aboutText('Darken color by a specified amount')
          .arg(
            new Arg('amount')
              .helpText('Amount of lightness to subtract (number between 0.0 and 1.0)')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('rotate')
          .aboutText('Rotate the hue channel by the specified angle')
          .longAboutText(
            'Rotate the HSL hue channel of a color by the specified angle (in degrees). A rotation by 180° returns the complementary color. A rotation by 360° returns to the original color.',
          )
          .arg(
            new Arg('degrees')
              .helpText('angle by which to rotate (in degrees, can be negative)')
              .isRequired(),
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('complement')
          .aboutText('Get the complementary color (hue rotated by 180°)')
          .longAboutText('Compute the complementary color by rotating the HSL hue channel by 180°.')
          .arg(colorArg()),
      )
      .subcommand(
        new Command('gray')
          .aboutText('Create a gray tone from a given lightness')
          .longAboutText('Create a gray tone from a given lightness value.')
          .arg(
            new Arg('lightness')
              .helpText('Lightness of the created gray tone (number between 0.0 and 1.0)')
              .isRequired(),
          ),
      )
      .subcommand(
        new Command('to-gray')
          .aboutText('Completely desaturate a color (preserving luminance)')
          .longAboutText(
            "Completely desaturate the given color while preserving the luminance.\n\nFor a definition of 'luminance', see:\n\n  https://www.w3.org/TR/2008/REC-WCAG20-20081211/#relativeluminancedef",
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('textcolor')
          .aboutText('Get a readable text color for the given background color')
          .longAboutText(
            'Return a readable foreground text color (either black or white) for a given background color. This can also be used in the opposite way, i.e. to create a background color for a given text color.',
          )
          .arg(colorArg()),
      )
      .subcommand(
        new Command('colorcheck')
          .aboutText('Check if your terminal emulator supports 24-bit colors.'),
      )
      .subcommand(helpCommand)
      .arg(
        new Arg('color-mode')
          .long('color-mode')
          .short('m')
          .value_name('mode')
          .helpText('Specify the terminal color mode: 24bit, 8bit, off, *auto*')
          .possible(COLOR_MODE_OPTIONS)
          .default('auto')
          .hidePossible()
          .hideDefault(),
      )
      .arg(
        new Arg('force-color')
          .short('f')
          .long('force-color')
          .actionIs(ArgAction.SetTrue)
          .helpText('Alias for --mode=24bit'),
      )
      .arg(
        new Arg('color-picker')
          .long('color-picker')
          .actionIs(ArgAction.Set)
          .possible(COLOR_PICKER_TOOL_NAMES)
          .ignore_case()
          .helpText('Use a specific tool to pick the colors'),
      )
  );
}

/**
 * Build the command tree with the automatic help arguments added.
 *
 * @returns {Command}
 */
export function buildCliWithHelp() {
  const root = buildCli();
  for (const command of allCommands(root)) {
    command.buildHelpArgs();
  }
  return root;
}

/**
 * @param {Command} command
 * @returns {Command[]}
 */
function allCommands(command) {
  return [command, ...command.subcommands.flatMap(allCommands)];
}
