#include <stdio.h>
#include <stdlib.h>
int	main(int argc, char **argv)
{
	int	n;

	if (argc != 2)
	{
		printf("\n");
		return (0);
	}
	n = atoi(argv[1]);
	for (int i = 1; i <= 9; i++)
		printf("%d x %d = %d\n", i, n, i * n);
	return (0);
}
