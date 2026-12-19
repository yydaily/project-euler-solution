#include <iostream>
#include <vector>
#include <iomanip>

double expected(int n) {
    double total = 0;
    for (int i = 2; i <= n; ++i) {
        // An insertion of rank r < i costs 2^(r-1) moves.
        total += ((1LL << (i-1))-1)/(double)i;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(2) << expected(30) << '\n';
}
