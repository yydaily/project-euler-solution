#include <iostream>
#include <iomanip>
double solve(int k) {
    int n = k*(k-1)/2 + 1;
    double probability = 1;
    for (int i = 2; i <= k; ++i) {
        if (i > 2) probability *= n;
        for (int j = 0; j < i; ++j)
            probability /= n-j;
    }
    return probability;
}

int main() {
    std::cout << std::scientific << std::setprecision(10) << solve(7) << '\n';
}
