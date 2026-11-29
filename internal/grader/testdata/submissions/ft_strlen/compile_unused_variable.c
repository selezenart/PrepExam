/* want: compile error */
int	ft_strlen(char *str)
{
	int	i;
	int	unused;

	i = 0;
	while (str[i])
		i++;
	return (i);
}
