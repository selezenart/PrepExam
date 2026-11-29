#include <stdio.h>
#include <stdlib.h>
static int	is_prime(long n)
{
	if (n < 2)
		return (0);
	for (long d = 2; d * d <= n; d++)
		if (n % d == 0)
			return (0);
	return (1);
}
int	main(int argc, char **argv)
{
	long	sum = 0;
	long	n = (argc == 2) ? atol(argv[1]) : 0;

	for (long i = 2; i <= n; i++)
		if (is_prime(i))
			sum += i;
	printf("%ld\n", sum);
	return (0);
}
