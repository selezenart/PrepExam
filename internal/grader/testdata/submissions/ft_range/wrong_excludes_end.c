/* want: wrong output|crash */
#include <stdlib.h>

int	*ft_range(int start, int end)
{
	int	len = (start < end ? end - start : start - end);
	int	*r = malloc(sizeof(int) * (len + 1));
	int	i = 0;

	while (i < len)
	{
		r[i] = start < end ? start + i : start - i;
		i++;
	}
	r[len] = 0;
	return (r);
}
