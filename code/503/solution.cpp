#include <iostream>
#include <vector>
#include <iomanip>

double solve(int n) {
    // Normalize the expected rank by n+1.
    double value = 0.5;
    for (int i = n-1; i > 0; i--) {
        int k = (int)(value*(i+1));
        if (k == 0) break;
        value -= (value-(k+1)/(2.0*(i+1)))*k/i;
    }
    return (n+1)*value;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve(1000000) << '\n';
}
