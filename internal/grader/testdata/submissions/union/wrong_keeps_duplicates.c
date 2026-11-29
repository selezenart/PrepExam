/* want: wrong output */
#include <unistd.h>

int	main(int argc, char **argv)
{
	if (argc == 3)
		for (int a = 1; a <= 2; a++)
			for (char *s = argv[a]; *s; s++)
				write(1, s, 1);
	write(1, "\n", 1);
	return (0);
}
