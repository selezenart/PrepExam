#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	char	*w;

	if (argc == 2 && (w = strtok(argv[1], " \t")))
		printf("%s", w);
	printf("\n");
	return (0);
}
