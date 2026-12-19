#include <iostream>
#include <vector>
#include <iomanip>

double solve(int days) {
    double good = 1, total = 0;
    for (int r = 1; r <= days; ++r) {
        if (2*r > days) good = 0;
        else good *= (double)(days-2*r+2)*(days-2*r+1)/((days-r+1)*(days-r));
        total += (1-good)*days/r;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(4) << solve(10000) << '\n';
}
