#include <stdlib.h>
int	*ft_range(int start, int end)
{
	long	step = (start <= end) ? 1 : -1;
	long	n = (end - (long)start) * step + 1;
	int		*r = malloc(sizeof(int) * n);

	for (long i = 0; i < n; i++)
		r[i] = (int)(start + i * step);
	return (r);
}
