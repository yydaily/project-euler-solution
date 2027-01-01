#include <cmath>
#include <iostream>
#include <vector>
#include <iomanip>

long long solve(long long n) {
    long long total = 0;
    for (long long step = 1; step <= 19; step *= 19) {
        long long bound = 4*step*n;
        std::vector<int> blocked((int)(std::sqrt(bound)/step)+1);
        for (long long b = 1; 156*b*b < bound; ++b) {
            if (step == 19 && b%19 == 0) continue;
            int first = (int)(9*b/step)+1;
            int last = (int)((17*b+(long long)std::sqrt(5*bound+4*b*b))/(5*step));
            // a = step*k. Mark only the k sharing a prime with this b.
            int w = (int)b;
            for (int p = 2; w > 1; ++p) {
                if (p*p > w) p = w;
                if (w%p != 0) continue;
                for (int k = (first+p-1)/p*p; k <= last; k += p) blocked[k] = (int)b;
                while (w%p == 0) w /= p;
            }
            for (int k = first; k <= last; ++k) {
                if (blocked[k] == b || (step == 1 && k%19 == 0)) continue;
                long long a = step*k;
                long long scale = step * (a%2 == 1 && b%2 == 1 ? 4 : 1);
                long long z = 5*a*a - 34*a*b + 57*b*b;
                if (z > scale*n) continue;
                long long x = 4*a*b, y = 3*a*a - 34*a*b + 95*b*b;
                if (x <= y) total += (x+y+z)/scale;
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000000) << '\n';
}
