#include <stdio.h>
#include <stdlib.h>
int	main(int argc, char **argv)
{
	long	n;
	int		first = 1;

	if (argc == 2)
	{
		n = atol(argv[1]);
		if (n == 1)
			printf("1");
		for (long d = 2; n > 1; d++)
		{
			if (d * d > n)
				d = n;
			while (n % d == 0)
			{
				printf(first ? "%ld" : "*%ld", d);
				first = 0;
				n /= d;
			}
		}
	}
	printf("\n");
	return (0);
}
