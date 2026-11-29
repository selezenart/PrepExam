#include <stdio.h>
#include <stdlib.h>
char	*ft_itoa(int nbr)
{
	char	*s = malloc(12);

	snprintf(s, 12, "%d", nbr);
	return (s);
}
