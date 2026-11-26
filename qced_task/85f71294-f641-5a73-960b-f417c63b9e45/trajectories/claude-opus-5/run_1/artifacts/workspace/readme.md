![heroimg.png](https://u.peppe.rs/6G.png)

# eva

simple calculator REPL, similar to `bc(1)`, with syntax highlighting and persistent history

![eva.png](https://u.peppe.rs/kP.png)

### installation

eva is a Node.js program, it needs Node.js 22 or newer and no dependencies at all.

- npm
```shell
$ npm install --global eva
```

- manual
```shell
$ git clone https://github.com/nerdypepper/eva
$ cd eva
$ node bin/eva.js
```

### usage

```shell
Calculator REPL similar to bc(1)

Usage: eva [OPTIONS] [INPUT]

Arguments:
  [INPUT]  Optional expression string to run eva in command mode

Options:
  -f, --fix <FIX>                Number of decimal places in output (1 - 64) [default: 10]
  -b, --base <RADIX>             Radix of calculation output (1 - 36) [default: 10]
  -a, --angle_unit <angle_unit>  Angle unit [default: degree] [possible values: degree, radian, gradian]
  -h, --help                     Print help
  -V, --version                  Print version
```

type out an expression and hit enter, repeat.

```shell
> 1 + sin(30)
1.5
> floor(sqrt(3^2 + 5^2))
5
> 5sin(45) + cos(0)
4.53553
```

### updating

- npm
```shell
$ npm update --global eva
```

- manual
```shell
$ git -C /path/to/eva pull
$ npm install --global /path/to/eva
```

### testing

the test suite is written for the test runner built into Node.js, there is
nothing to install:

```shell
$ npm test
```

which runs

```shell
$ node --test
```

the same gates the continuous integration uses are `npm run lint` (unused and
undefined names, syntax errors) and `npm run format` (tabs, carriage returns,
trailing white space, final newline).

### operators

 - binary operators: `+ - * / ^ **`
 - unary operators: `+ -`

### constants

some constants available in the standard library.

```
e      pi
```

examples:
```
pi * 5^2  # πr²
```

### functions

all trigonometric functions expect input in the unit given by `--angle_unit`,
degrees by default.

```
1 argument:
sin    cos     tan    csc    sec    cot    sinh   cosh   tanh
asin   acos    atan   acsc   asec   acot   ln     log2   log10
sqrt   ceil    floor  abs

2 arguments:
log    nroot

deg(x) - convert x to degrees
rad(x) - convert x to radians
```

examples:
```
sqrt(sin(30)) # parentheses are mandatory for functions

log10100      # no
log10(100)    # yes

log(1, 10)    # function with two arguments
```

### quality of life features

 - auto insertion of `*` operator
```
>12sin(45(2))             # 12 * sin(45 * (2))
12
```

 - auto balancing of parentheses
```
>ceil(sqrt(3^2 + 5^2      # ceil(sqrt(3^2 + 5^2))
6
```

 - use previous answer with `_`
```
> sin(pi)
0.0548036650
> _^2
0.0030034417
>
```

- super neat error handling
```
> 1 + ln(-1)
Domain Error: Out of bounds!
```

 - syntax highlighting

### todo

 - ~~add support for variables (pi, e, _ (previous answer))~~
 - ~~syntax highlighting~~
 - ~~multiple arg functions~~
 - ~~screenshots~~
 - ~~create logo~~
 - ~~unary operators (minus, plus)~~
 - ~~add detailed error handler~~
 - ~~add unit tests~~
 - ~~lineditor~~ with syntax highlighting
 - ~~add more functions~~

### contributors

the community has helped eva come a long way, but these devs deserve a
special mention for their contributions:

[Ivan Tham](https://github.com/pickfire)
[Milan Marković](https://github.com/hepek)
[asapokl](https://github.com/kzoper)
