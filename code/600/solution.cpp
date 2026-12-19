#include <iostream>
#include <vector>

long long solve(int n) {
    std::vector<int> coeff{1};
    // Replace every denominator by 1-z^12.
    for (int step : {1, 2, 3, 4, 6}) {
        int size = (int)coeff.size();
        std::vector<int> next(size+12-step);
        for (int i = 0; i < size; ++i)
            for (int shift = 0; shift < 12; shift += step)
                next[i+shift] += coeff[i];
        coeff = next;
    }
    long long total = 0;
    for (int i = 0; i < (int)coeff.size() && i <= n-6; ++i) {
        if ((n-6-i)%12 != 0) continue;
        long long k = (n-6-i)/12;
        long long ways = (k+1)*(k+2)*(k+3)*(k+4)/24;
        total += coeff[i]*ways;
    }
    return total;
}

int main() {
    std::cout << solve(55106) << '\n';
}
