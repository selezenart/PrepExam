#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	unsigned char	c;

	for (int i = 0; argc == 2 && argv[1][i]; i++)
	{
		c = (unsigned char)argv[1][i];
		if (islower(c))
			c = (unsigned char)('a' + 'z' - c);
		else if (isupper(c))
			c = (unsigned char)('A' + 'Z' - c);
		putchar(c);
	}
	putchar('\n');
	return (0);
}
