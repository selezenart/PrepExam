#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	char	*w;
	char	*last = NULL;

	if (argc == 2)
		for (w = strtok(argv[1], " \t"); w; w = strtok(NULL, " \t"))
			last = w;
	printf("%s\n", last ? last : "");
	return (0);
}
