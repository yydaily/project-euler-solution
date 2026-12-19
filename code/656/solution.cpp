#include <iostream>
#include <vector>
#include <iomanip>

const long long MOD = 1000000000000000LL;

long long firstSum(int n, int count, int root) {
    int m = 0, d = 1, a = root;
    long long previous = 0, current = 1, total = 0;
    bool upper = true;
    while (count > 0) {
        m = d*a-m;
        d = (n-m*m)/d;
        a = (root+m)/d;
        if (upper) {
            long long k = count < a ? count : a;
            total = (total+k*previous+k*(k+1)/2*current)%MOD;
            count -= (int)k;
        }
        long long next = (previous+a*current)%MOD;
        previous = current;
        current = next;
        upper = !upper;
    }
    return total;
}

long long solve() {
    long long total = 0;
    int root = 1;
    for (int n = 2; n <= 1000; ++n) {
        if ((root+1)*(root+1) == n) ++root;
        else total = (total+firstSum(n, 100, root))%MOD;
    }
    return total;
}

int main() {
    std::cout << std::setw(15) << std::setfill('0') << solve() << '\n';
}
