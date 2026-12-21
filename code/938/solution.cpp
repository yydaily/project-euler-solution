#include <iostream>
#include <iomanip>
double solve(int red, int black) {
    if (red % 2 == 1) return 0;
    double redWins = 1;
    for (int j = 0; j < black; ++j) {
        double x = red + 2*j;
        redWins *= x / (x+1);
    }
    return 1 - redWins;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve(24690, 12345) << '\n';
}
