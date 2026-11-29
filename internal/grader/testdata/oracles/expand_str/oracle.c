#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	const char	*gap = "";

	if (argc == 2)
		for (char *w = strtok(argv[1], " \t"); w; w = strtok(NULL, " \t"), gap = "   ")
			printf("%s%s", gap, w);
	printf("\n");
	return (0);
}
