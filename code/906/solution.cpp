#include <iostream>
#include <iomanip>
double solve(int n) {
    double diagonal = 1, total = 1;
    for (int s = 1; s < n; ++s) {
        diagonal = (2.0*(n-s)*diagonal + 2.0*n)/(2.0*n-s);
        total += diagonal/(s+1);
    }
    return total / n;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve(20000) << '\n';
}
