#include <stdio.h>
#include <stdlib.h>
int	main(int argc, char **argv)
{
	if (argc == 2)
		printf("%x", (unsigned)atoi(argv[1]));
	printf("\n");
	return (0);
}
