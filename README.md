# BergsagelFever
**BergsagelFever** converts SVGs into equations that can be graphed in graphing calculators.

## Usage
### General
```bash
bsgl input.svg 
```
Replace `input.svg` with the file you want to start with.

### Desmos
If you want to use it in Desmos format, run:
```bash
bsgl input.svg --format desmos
```
That gives you an array of Desmos expressions. You can then go to [Desmos](https://desmos.com/calculator) and open up the developer console. 

In the Console tab, you can then paste:
```javascript
Calc.setExpressions(/* your expressions here */);

```

Ensure you delete the comment symbols (`/*` and `*/`).

Larger, more detailed images struggle far more on Desmos than less detailed images.

## Requirements
- svg for upload

## License
This software is permissively licensed under the [BSD-3-Clause license](https://choosealicense.com/licenses/bsd-3-clause/).

## Why the name?
- **Bergsagel**: Mr. Bergsagel, the AP Precalculus teacher at BASIS Phoenix who inspired this project.
- **Fever**: the project is the product of a feverish rant about SVG's and also connects to the overall concept of "Bergsagel Fever" which conveys the ideal of writing feverishly on whiteboards during AP preparation season.