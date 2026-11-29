#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	unsigned char	*s;
	int				end;

	if (argc < 2)
		printf("\n");
	for (int a = 1; a < argc; a++)
	{
		for (s = (unsigned char *)argv[a]; *s; s++)
		{
			end = (s[1] == '\0' || s[1] == ' ' || s[1] == '\t');
			putchar(end ? toupper(*s) : tolower(*s));
		}
		printf("\n");
	}
	return (0);
}
