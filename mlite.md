statement = create | insert | find | delete | drop;

create = "create" identifier;
insert = "insert" identifier object;
find = "find" identifier [object];
delete = "delete" identifier;
drop = "drop" identifier;

object = "{" [pair, {"," pair}] "}";
pair = identifier ":" value;
value = number | string | boolean | object | array | null;
number = negative | positive | zero;
negative = "-" number;
positive = number;
zero = "0";
array = "[" [value, {"," value}] "]";
null = "null";
boolean = "true" | "false";
