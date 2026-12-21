#include <iostream>
#include <vector>
#include <iomanip>
double solve(int n) {
    std::vector<int> mu(n+1);
    mu[1] = 1;
    double total = 0;
    for (int d = 1; d <= n; ++d) {
        if (mu[d] == 0) continue;
        for (int j = 2*d; j <= n; j += d) mu[j] -= mu[d];
        int m = n/d;
        double tail = 0, sum = 0;
        for (int j = 1; j <= m; ++j) {
            tail += 1.0/(m+1-j);
            sum += tail/(j*j);
        }
        total += mu[d]*sum/d/d/d;
    }
    return total/2;
}

int main() {
    std::cout << std::fixed << std::setprecision(13) << solve(10000) << '\n';
}
