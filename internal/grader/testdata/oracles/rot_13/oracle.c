#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	const char	*lo = "abcdefghijklmnopqrstuvwxyz";
	const char	*up = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
	unsigned char	c;

	for (int i = 0; argc == 2 && argv[1][i]; i++)
	{
		c = (unsigned char)argv[1][i];
		if (islower(c))
			c = (unsigned char)lo[(c - 'a' + 13) % 26];
		else if (isupper(c))
			c = (unsigned char)up[(c - 'A' + 13) % 26];
		putchar(c);
	}
	putchar('\n');
	return (0);
}
