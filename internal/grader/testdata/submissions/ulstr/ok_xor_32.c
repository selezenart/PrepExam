/* want: OK */
#include <unistd.h>

int	main(int argc, char **argv)
{
	char	c;

	if (argc == 2)
		for (int i = 0; argv[1][i]; i++)
		{
			c = argv[1][i];
			if ((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'))
				c ^= 32;
			write(1, &c, 1);
		}
	write(1, "\n", 1);
	return (0);
}
