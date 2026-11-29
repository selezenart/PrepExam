#include <stdlib.h>
#include <string.h>
/* Separators are exactly the subject's: space, tab, newline. */
char	**ft_split(char *str)
{
	const char	*sep = " \t\n";
	char		**out = calloc(strlen(str) / 2 + 2, sizeof(char *));
	size_t		n = 0;
	size_t		len;

	while (*str)
	{
		str += strspn(str, sep);
		len = strcspn(str, sep);
		if (len)
			out[n++] = strndup(str, len);
		str += len;
	}
	return (out);
}
