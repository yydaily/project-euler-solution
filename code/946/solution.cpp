#include <iostream>
#include <algorithm>
long long solve(int target) {
    long long a = 2, b = 3, c = 3, d = 2, sum = 0;
    int count = 0;
    for (int p = 2; ; ++p) {
        bool prime = true;
        for (int q = 2; q*q <= p; ++q)
            if (p%q == 0) { prime = false; break; }
        if (!prime) continue;

        long long oldA = a, oldC = c;
        a = 2*a+b;
        b = oldA;
        c = 2*c+d;
        d = oldC;
        long long x = 0, y = 0, z = 0, t = 0, prior = 0;
        int mark = 0, saved = 0, span = 1, left = p;
        while (true) {
            while (c*(c+d) > 0 && a/c == (a+b)/(c+d)) {
                long long v = a/c;
                sum += v;
                if (++count == target) return sum;
                long long u = a-v*c, w = b-v*d;
                a = c;
                b = d;
                c = u;
                d = w;
            }
            if (left == 0) break;
            if (a == x && b == y && c == z && d == t) {
                int steps = mark-left, out = count-saved;
                int copies = std::min(left/steps, (target-count-1)/out);
                left -= steps*copies;
                sum += (sum-prior)*copies;
                count += out*copies;
                if (left == 0) break;
            }
            if (mark == 0 || mark-left >= span) {
                x = a;
                y = b;
                z = c;
                t = d;
                mark = left;
                saved = count;
                prior = sum;
                span *= 2;
            }
            oldA = a;
            oldC = c;
            a += b;
            b = oldA;
            c += d;
            d = oldC;
            --left;
        }
    }
}

int main() {
    std::cout << solve(100000000) << '\n';
}
