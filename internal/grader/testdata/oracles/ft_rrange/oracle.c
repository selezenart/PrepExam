#include <stdlib.h>
int	*ft_rrange(int start, int end)
{
	long	step = (end <= start) ? 1 : -1;
	long	n = (start - (long)end) * step + 1;
	int		*r = malloc(sizeof(int) * n);

	for (long i = 0; i < n; i++)
		r[i] = (int)(end + i * step);
	return (r);
}
