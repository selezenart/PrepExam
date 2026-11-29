#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	char	*first;
	char	*w;

	if (argc >= 2 && (first = strtok(argv[1], " \t")))
	{
		while ((w = strtok(NULL, " \t")))
			printf("%s ", w);
		printf("%s", first);
	}
	printf("\n");
	return (0);
}
