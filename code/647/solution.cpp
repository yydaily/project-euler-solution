#include <algorithm>
#include <cmath>
#include <iostream>

int main() {
    const long long limit = 1000000000000LL;
    long long total = 0;
    for (long long d = 1; ; d += 2) {
        long long c = d-2;
        // B = c^2 * (A-1) / (8*d), so both bounds constrain the same square.
        long long bound = std::min(limit, 1+8*d*limit/(c*c));
        long long m = ((long long)std::sqrt(bound)-1)/(2*d);
        if (m == 0) break;
        long long sum = m*(m+1)/2;
        long long squares = m*(m+1)*(2*m+1)/6;
        total += m + (d+2)*(d+2)*((d*squares+sum)/2);
    }
    std::cout << total << '\n';
}
