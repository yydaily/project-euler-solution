#include <iostream>
#include <iomanip>
#include <vector>

double solve(int n) {
    std::vector<double> prob(n+1), mean(n+1);
    prob[1] = 1;
    for (int i = 2; i <= n; ++i) {
        // Distinct parents after i independent draws from n positions.
        for (int j = i; j >= 1; --j) {
            prob[j] = (j*prob[j] + (n-j+1)*prob[j-1])/n;
        }
        double cost = 1;
        for (int j = 1; j < i; ++j) cost += prob[j]*mean[j];
        mean[i] = cost/(1-prob[i]);
    }
    return mean[n];
}

int main() {
    std::cout << std::fixed << std::setprecision(6) << solve(1000) << '\n';
}
