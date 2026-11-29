#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	unsigned char	c;
	int				times;

	for (int i = 0; argc == 2 && argv[1][i]; i++)
	{
		c = (unsigned char)argv[1][i];
		times = isalpha(c) ? tolower(c) - 'a' + 1 : 1;
		while (times--)
			putchar(c);
	}
	putchar('\n');
	return (0);
}
