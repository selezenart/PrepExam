#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	char	*words[4096];
	int		n = 0;

	if (argc == 2)
		for (char *w = strtok(argv[1], " \t"); w && n < 4096; w = strtok(NULL, " \t"))
			words[n++] = w;
	while (n--)
		printf("%s%s", words[n], n ? " " : "");
	printf("\n");
	return (0);
}
