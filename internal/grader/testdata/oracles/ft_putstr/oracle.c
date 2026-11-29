#include <string.h>
#include <unistd.h>
void	ft_putstr(char *str) { (void)!write(1, str, strlen(str)); }
