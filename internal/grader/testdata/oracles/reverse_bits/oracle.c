unsigned char	reverse_bits(unsigned char octet)
{
	unsigned char	r = 0;

	for (int i = 0; i < 8; i++)
		if (octet & (1 << i))
			r |= (unsigned char)(0x80 >> i);
	return (r);
}
