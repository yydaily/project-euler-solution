#include <iostream>
#include <vector>
#include <algorithm>

using namespace std;
using i64 = long long;

const int BOUND = 630000;  // A second prime square gives 4 * p^3 < 10^18.
vector<int> primes;
int divisor[BOUND + 1], phi[BOUND + 1];
vector<int> active;

int gcd(int x, int y) {
    while (y != 0) {
        int r = x % y;
        x = y;
        y = r;
    }
    return x;
}

int extend(int p, i64 budget, int common);

int visit(i64 budget, int ceiling, int common) {
    int missing = 0, phiGcd = 0;
    for (int q : active) {
        if (phi[q] == 1)
            missing = max(missing, q);
        phiGcd = gcd(phiGcd, phi[q]);
    }
    if (missing >= ceiling || (i64) missing * missing > budget)
        return 0;
    int count = (missing == 0 && common == 1 && phiGcd == 1) ? 1 : 0;
    if (budget < 4)
        return count;

    // Any prime absent from phi must have exponent at least three.
    int lo = 0, hi = primes.size();
    while (lo < hi) {
        int mid = (lo + hi) / 2;
        if (primes[mid] < missing)
            lo = mid + 1;
        else
            hi = mid;
    }
    int size = active.size();
    for (int i = lo; i < (int) primes.size(); ++i) {
        int p = primes[i];
        if (p >= ceiling || (i64) p * p * p > budget)
            break;
        count += extend(p, budget, common);
    }
    // Also try primes already in phi whose squares fit but cubes do not.
    for (int i = 0; i < size; ++i) {
        int p = active[i];
        i64 square = (i64) p * p;
        if (missing <= p && p < ceiling && square <= budget && square * p > budget)
            count += extend(p, budget, common);
    }
    return count;
}

int extend(int p, i64 budget, int common) {
    int size = active.size();
    int old = phi[p];
    if (p == 2) {
        // No smaller prime can follow. Only the exponent of 2 changes.
        int other = 0, count = 0;
        for (int q : active)
            if (q != 2) other = gcd(other, phi[q]);
        int e = old == 0 ? 3 : 2;
        for (i64 left = budget >> e; left > 0; left /= 2, ++e)
            if (gcd(common, e) == 1 && gcd(other, old + e - 1) == 1) ++count;
        return count;
    }
    if (old == 0)
        active.push_back(p);
    for (int n = p - 1; n > 1; n /= divisor[n]) {
        int q = divisor[n];
        if (phi[q]++ == 0)
            active.push_back(q);
    }

    int exponent = old == 0 ? 3 : 2;
    i64 left = budget / p / p;
    if (exponent == 3)
        left /= p;
    int count = 0;
    while (left > 0) {
        phi[p] = old + exponent - 1;
        count += visit(left, p, gcd(common, exponent));
        ++exponent;
        left /= p;
    }

    // Undo exactly the factors of p^(exponent-1) and p-1 added here.
    phi[p] = old;
    for (int n = p - 1; n > 1; n /= divisor[n])
        --phi[divisor[n]];
    active.resize(size);
    return count;
}

int solve() {
    for (int p = 2; p <= BOUND; ++p) {
        if (divisor[p] != 0)
            continue;
        primes.push_back(p);
        for (int j = p; j <= BOUND; j += p)
            divisor[j] = p;
    }
    return visit(1000000000000000000LL - 1, BOUND + 1, 0);
}

int main() {
    cout << solve() << '\n';
}
