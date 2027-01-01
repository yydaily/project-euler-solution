#include <iostream>
#include <algorithm>
#include <vector>
long long solve(int limit) {
    std::vector<int> spf(limit+1);
    for (int p = 3; p <= limit; p += 2)
        if (!spf[p])
            for (int j = p; j <= limit; j += 2*p)
                if (!spf[j]) spf[j] = p;

    std::vector<long long> odd{1}, prev{1};
    int count = 1, prevScale = 2;
    long long total = 0;
    for (int n = 3; n <= limit; ++n) {
        int x = n, scale = 1;
        odd.resize(1);
        while (x%2 == 0) {
            x /= 2;
            scale *= 2;
        }
        while (x > 1) {
            int p = spf[x], power = 1, size = (int)odd.size();
            while (x%p == 0) {
                x /= p;
                power *= p;
                for (int i = 0; i < size; ++i) odd.push_back(odd[i]*power);
            }
        }

        int used = (int)odd.size();
        // Reversing each divisor list complements every prime exponent.
        for (int i = 0; i < count; ++i) {
            long long a = prev[i], b = prev[count-1-i]*scale*prevScale;
            for (int j = 0; j < used; ++j)
                total += std::max(a*odd[j], b*odd[used-1-j])-n;
        }
        prev.swap(odd);
        count = used;
        prevScale = scale;
    }
    return total;
}

int main() {
    std::cout << solve(1234567) << '\n';
}
