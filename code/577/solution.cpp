#include <iostream>
#include <vector>

long long choose(long long n, int k) {
    long long result = 1;
    for (int i = 1; i <= k; ++i)
        result = result*(n-i+1)/i;
    return result;
}

long long solve(int n) {
    int m = n/3, r = n%3;
    long long row[4];
    for (int j = 0; j < 4; ++j)
        row[j] = choose(3*j+r+3, 3);
    long long total = 0;
    for (int d = 0; d < 4; ++d) {
        total += row[0]*choose(m+1, d+2);
        for (int j = 0; j < 3-d; ++j)
            row[j] = row[j+1] - row[j];
    }
    return total;
}

int main() {
    std::cout << solve(12345) << '\n';
}
