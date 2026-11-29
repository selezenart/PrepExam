#include <ctype.h>
#include <string.h>
/* Straight from the subject: digits from "0123456789abcdef" cut to the base,
 * either case, and a '-' only as the very first character. */
int	ft_atoi_base(const char *str, int str_base)
{
	const char	*digits = "0123456789abcdef";
	long		n = 0;
	int			neg = (str[0] == '-');
	const char	*p;

	for (str += neg; *str; str++)
	{
		p = strchr(digits, tolower((unsigned char)*str));
		if (!p || p - digits >= str_base)
			break;
		n = n * str_base + (p - digits);
	}
	return ((int)(neg ? -n : n));
}
