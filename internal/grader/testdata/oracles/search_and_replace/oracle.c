#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	char	*p;

	if (argc == 4 && strlen(argv[2]) == 1 && strlen(argv[3]) == 1)
	{
		for (p = argv[1]; (p = strchr(p, argv[2][0])); p++)
			*p = argv[3][0];
		printf("%s", argv[1]);
	}
	printf("\n");
	return (0);
}
