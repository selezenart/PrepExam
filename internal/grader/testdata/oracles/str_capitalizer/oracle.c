#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	unsigned char	*s;
	int				start;

	if (argc < 2)
		printf("\n");
	for (int a = 1; a < argc; a++)
	{
		start = 1;
		for (s = (unsigned char *)argv[a]; *s; s++)
		{
			putchar(start ? toupper(*s) : tolower(*s));
			start = (*s == ' ' || *s == '\t');
		}
		printf("\n");
	}
	return (0);
}
