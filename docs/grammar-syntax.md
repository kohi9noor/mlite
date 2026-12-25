
BNF (backus-naur form) and EBNF (extended backus-naur form) are formal notations used to define the syntax of a language.

for example they can describe: 
  - How to write arithmetic expressions
  - how to define a variable
  - how to write if else statements 
  - how to define a function


### BNF (Backus-Naur Form)
is notation used to represent the grammar of a programming language using production rules. 

A production rule describes how a symbol can be replaced by other symbols. 

for example:
```
<non-terminal> ::= expression
```

here: 
- `<non-terminal>` is a symbol that can needs to defined.
- `::=` Means "is defined as".
- `expression`: the symbols or the rules used to define it.

example: arithmetic expressions

```txt

<digit> := 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9
<number> := <digit> | <digit><number>
<operator> := + | - | * | /
<expression> := <number> | <number> <operator> <number>
```


### EBNF (Extended Backus-Naur Form) 
it's an extension of BNF that make grammar rules shorter, simpler, and easier to understand.

isntead of writing complicated recursive rules, EBNF provides convenient symbols for repetition and optional elements. 

common EBNF symbols:
- `|`: means "or".
- `=`: means "defined as".
- `[ ]`: means "optional".
- `{ }`: means repeat "zero or more times".
- `( )`: means "grouping".
- `;`: means "end of rule".
- `,`: means "or"


Arithmetic Expressions

In BNF: 
```

<digit> := 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9
<number> :: = <digit> | <digit><number>
```

in EBNF: 
```

digit = 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9;

number = digit { digit };

```

if else statements: 

```BNF
<if_stateent> := if (<condition>) <statement> else <statement>
```

```EBNF
if-statement = "if", "(", <condition>, ")", <statement> ["else", <statement>];
```
