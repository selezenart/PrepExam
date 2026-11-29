/* want: wrong output */
/* Reverses into a static buffer and returns that, leaving str untouched. */
char	*ft_strrev(char *str)
{
	static char	buf[4096];
	int			len = 0;
	int			i = 0;

	while (str[len])
		len++;
	while (i < len)
	{
		buf[i] = str[len - 1 - i];
		i++;
	}
	buf[len] = '\0';
	return (buf);
}
