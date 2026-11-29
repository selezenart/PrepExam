/* want: OK */
#include <stdlib.h>

char	*ft_itoa(int nbr)
{
	long	n = nbr;
	long	tmp;
	int		len = (n <= 0);
	char	*s;

	tmp = n;
	while (tmp)
	{
		tmp /= 10;
		len++;
	}
	s = malloc(len + 1);
	if (!s)
		return (0);
	s[len] = '\0';
	if (n < 0)
	{
		s[0] = '-';
		n = -n;
	}
	if (n == 0)
		s[0] = '0';
	while (n)
	{
		s[--len] = n % 10 + '0';
		n /= 10;
	}
	return (s);
}
