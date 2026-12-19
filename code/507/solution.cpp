#include <iostream>
#include <vector>
#include <cstdlib>

long long norm(const long long* a) {
    return std::abs(a[0])+std::abs(a[1])+std::abs(a[2]);
}

long long shortest(long long* a, long long* b, long long* c) {
    while (true) {
        if (norm(a) > norm(b)) {
            long long* tmp = a;
            a = b;
            b = tmp;
        }
        if (norm(a) == 0) return 0;
        // The quotient accelerates the search. Both neighbours certify the minimum.
        int i = 0;
        for (int j = 1; j < 3; j++)
            if (std::abs(a[j]) > std::abs(a[i])) i = j;
        long long q = (long long)((double)b[i]/a[i]+((b[i]<0) == (a[i]<0) ? 0.5 : -0.5));
        for (int step = 0; step < 3; step++) {
            long long k = step == 0 ? q : (step == 1 ? 1 : -1);
            for (int j = 0; j < 3; j++) c[j] = b[j]-k*a[j];
            if (norm(c) < norm(b)) break;
            if (step == 2) return norm(a);
        }
        long long* tmp = b;
        b = c;
        c = tmp;
    }
}

long long solve(int n) {
    long long x = 0, y = 0, z = 1, total = 0;
    long long r[12], a[3], b[3], c[3];
    for (int t = 0; t < n; t++) {
        for (int i = 0; i < 12; i++) {
            r[i] = y;
            long long next = (x+y+z)%10000000;
            x = y;
            y = z;
            z = next;
        }
        a[0] = r[0]-r[1];
        a[1] = r[2]+r[3];
        a[2] = r[4]*r[5];
        b[0] = r[6]-r[7];
        b[1] = r[8]+r[9];
        b[2] = r[10]*r[11];
        total += shortest(a,b,c);
    }
    return total;
}

int main() {
    std::cout << solve(20000000) << '\n';
}
