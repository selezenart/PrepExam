#include <unistd.h>
void	print_bits(unsigned char octet)
{
	char	buf[8];

	for (int i = 0; i < 8; i++)
		buf[i] = (octet & (0x80 >> i)) ? '1' : '0';
	(void)!write(1, buf, 8);
}
