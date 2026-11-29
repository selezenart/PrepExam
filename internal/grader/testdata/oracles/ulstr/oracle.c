#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	unsigned char	c;

	for (int i = 0; argc == 2 && argv[1][i]; i++)
	{
		c = (unsigned char)argv[1][i];
		putchar(islower(c) ? toupper(c) : tolower(c));
	}
	putchar('\n');
	return (0);
}
