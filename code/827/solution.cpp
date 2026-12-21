#include <iostream>
#include <cmath>
#include <vector>
using Int = long long;
using List = std::vector<Int>;
constexpr Int mod = 409120391;

List divisors(Int n) {
    List out{1};
    while (n % 2 == 0) n /= 2;
    for (Int p = 3; n > 1; p += 2) {
        if (p*p > n) p = n;
        auto size = out.size();
        Int power = 1;
        while (n % p == 0) {
            n /= p;
            power *= p;
            for (size_t i = 0; i < size; ++i) out.push_back(out[i]*power);
        }
    }
    return out;
}

void partitions(Int n, Int bound, const List& div, List& path, std::vector<List>& out) {
    if (n == 1) {
        out.push_back(path);
        return;
    }
    for (Int d : div) {
        if (d <= 1 || d > bound || n % d) continue;
        path.push_back(d/2);
        partitions(n/d, d, div, path, out);
        path.pop_back();
    }
}

Int minimum(Int target) {
    List one, three;
    for (int p = 3; p < 500; p += 2) {
        bool prime = true;
        for (int d = 3; d*d <= p; d += 2)
            if (p % d == 0) prime = false;
        if (prime) (p % 4 == 1 ? one : three).push_back(p);
    }
    List best, path;
    Int s = target + 1;
    auto div = divisors(s);
    for (Int a : div) {
        Int b = 2*(s/a)-1;
        std::vector<List> left, right;
        partitions(a, a, div, path, left);
        partitions(b, b, divisors(b), path, right);
        for (const auto& l : left) for (const auto& r : right) {
            for (size_t even = 0; even <= 1 && even <= r.size(); ++even) {
                List e(500);
                if (even) e[2] = r[0]+1;
                for (size_t i = 0; i < l.size(); ++i) e[one[i]] = l[i];
                for (size_t i = even; i < r.size(); ++i) e[three[i-even]] = r[i];
                long double delta = 0;
                if (!best.empty()) {
                    for (int p = 2; p < 500; ++p)
                        if (e[p] != best[p]) delta += (e[p]-best[p])*std::log((long double)p);
                }
                if (best.empty() || delta < 0) best = e;
            }
        }
    }
    Int value = 1;
    for (Int p = 2; p < 500; ++p) {
        Int base = p;
        for (Int e = best[p]; e; e /= 2) {
            if (e % 2) value = value*base % mod;
            base = base*base % mod;
        }
    }
    return value;
}

Int solve() {
    Int total = 0, target = 1;
    for (int k = 1; k <= 18; ++k) {
        target *= 10;
        total += minimum(target);
    }
    return total % mod;
}

int main() {
    std::cout << solve() << '\n';
}
