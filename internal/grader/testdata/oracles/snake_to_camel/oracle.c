#include <ctype.h>
#include <stdio.h>
int	main(int argc, char **argv)
{
	for (unsigned char *s = (unsigned char *)(argc == 2 ? argv[1] : ""); *s; s++)
	{
		if (*s == '_' && s[1])
			putchar(toupper(*++s));
		else
			putchar(*s);
	}
	printf("\n");
	return (0);
}
