#include <iostream>
#include <vector>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


long long solve(int n) {
    std::vector<std::vector<int>> divisors(n+1);
    for (int i = 1; i <= n; ++i) {
        std::vector<int> list;
        int size = 0;
        for (int d = 1; d <= i; ++d) {
            if (i*i%d == 0) {
                list.push_back(d);
                ++size;
            }
        }
        divisors[i] = list;
        for (int j = size-2; j >= 0; --j)
            divisors[i].push_back(i*i/list[j]);
    }

    long long total = 0;
    for (int a = 2; a < n; ++a) {
        long long aa = (long long)a*a;
        for (int b = 1; b <= a*(n-a)/(n+a); ++b) {
            long long w = (long long)a*(a+b), hi = aa-b*b;
            long long lo = (w*w-1)/(n*b+w)+1;
            const auto& right = divisors[a+b];
            int left = right.size(), end = left;
            for (long long u : divisors[a]) {
                if (u > hi) break;
                // Both endpoints move left as u increases.
                while (end > 0 && u*right[end-1] > hi) --end;
                while (left > 0 && u*right[left-1] >= lo) --left;
                for (int i = left; i < end; ++i) {
                    long long v = right[i], d = u*v;
                    if ((aa-d)%b != 0 || gcd(v, aa/u) != 1) continue;
                    long long value = w*w/d-w;
                    if (value%b == 0) total += value/b;
                }
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000) << '\n';
}
