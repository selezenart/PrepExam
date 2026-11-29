/* want: wrong output|crash */
#include <stdlib.h>

/* Negates first, so INT_MIN stays negative and the digit loop misbehaves. */
char	*ft_itoa(int nbr)
{
	char	*s;
	int		len = (nbr <= 0);
	int		neg = (nbr < 0);
	int		tmp;

	if (neg)
		nbr = -nbr;
	tmp = nbr;
	while (tmp)
	{
		tmp /= 10;
		len++;
	}
	s = malloc(len + neg + 1);
	if (!s)
		return (0);
	s[len] = '\0';
	if (nbr == 0)
		s[0] = '0';
	while (nbr > 0)
	{
		s[--len] = nbr % 10 + '0';
		nbr /= 10;
	}
	if (neg)
		s[0] = '-';
	return (s);
}
