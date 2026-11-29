/* want: wrong output */
#include <unistd.h>

void	print_bits(unsigned char octet)
{
	int	i = 0;

	while (i < 8)
	{
		write(1, (octet >> i) & 1 ? "1" : "0", 1);
		i++;
	}
}
