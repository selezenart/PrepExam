/* want: forbidden function */
#include <stdio.h>
#include <string.h>

int	main(int argc, char **argv)
{
	int	i;

	if (argc == 2)
	{
		i = strlen(argv[1]);
		while (i--)
			printf("%c", argv[1][i]);
	}
	printf("\n");
	return (0);
}
