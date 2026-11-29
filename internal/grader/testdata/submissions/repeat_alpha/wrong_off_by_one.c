/* want: wrong output */
#include <unistd.h>

int	main(int argc, char **argv)
{
	int	n;

	if (argc == 2)
		for (char *s = argv[1]; *s; s++)
		{
			n = 1;
			if (*s >= 'a' && *s <= 'z')
				n = *s - 'a';
			else if (*s >= 'A' && *s <= 'Z')
				n = *s - 'A';
			while (n-- > 0)
				write(1, s, 1);
		}
	write(1, "\n", 1);
	return (0);
}
