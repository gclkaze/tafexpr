#docker run -d --name redis-stack-server -p 6379:6379 redis/redis-stack-server:latest
cwd=$(PWD)
all:
	java -jar antlr-4.13.1-complete.jar -Dlanguage=Go -o parser grammar/Tafexpr.g4
	sed -i -e '/Trick to prevent compiler error/d' -e '/^func (p \*TafexprParser) Index_expression()/,/^}/{/^errorExit:$$/d}' parser/tafexpr_parser.go # post-generation: drop the goto after return (go vet: unreachable) and the label it leaves unused
evaparser:
	java -jar antlr-4.13.1-complete.jar -Dlanguage=Go -o parser grammar/Evalang.g4