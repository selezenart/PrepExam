#include <stdio.h>
#include <string.h>
int	main(int argc, char **argv)
{
	if (argc == 2)
		for (size_t n = strlen(argv[1]); n > 0; n--)
			putchar(argv[1][n - 1]);
	putchar('\n');
	return (0);
}
