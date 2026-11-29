/* want: unexpected main */
#include <unistd.h>

int	ft_strlen(char *str)
{
	int	i = 0;

	while (str[i])
		i++;
	return (i);
}

int	main(void)
{
	return (ft_strlen("abc") != 3);
}
