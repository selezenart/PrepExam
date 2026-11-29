#include <stdlib.h>
#include <string.h>
char	*ft_strrev(char *str)
{
	size_t	n = strlen(str);
	char	*tmp = malloc(n + 1);
	for (size_t i = 0; i < n; i++)
		tmp[i] = str[n - 1 - i];
	memcpy(str, tmp, n);
	free(tmp);
	return (str);
}
