#include <iostream>
#include <vector>
#include <set>
using Int = long long;
using Wide = __int128;
constexpr Int mod = 1405695061;
constexpr Int limit = 1000000000000000000LL;

void visit(int k, const std::vector<Int>& row, Wide sum, std::set<Int>& seen) {
    seen.insert(row.back());
    int size = int(row.size());
    for (int i = size < k ? -1 : 0; i < size-1; ++i) {
        Wide x = i < 0 ? 1 : row[i];
        Wide y = (sum-x*x)/x;
        if (y > limit) continue;
        auto child = row;
        if (i >= 0) child.erase(child.begin()+i);
        child.push_back(Int(y));
        visit(k, child, sum-x*x+y*y, seen);
    }
}

Int cutoff(Int top, int depth) {
    Int lo = 2, hi = top+1;
    while (hi-lo > 1) {
        Int k = (lo+hi)/2;
        Wide a = 1, b = k-1;
        for (int r = 1; r < depth && b <= limit; ++r) {
            Wide next = k*b-a;
            a = b;
            b = next;
        }
        if (b <= limit) lo = k;
        else hi = k;
    }
    return lo;
}

Int prefix(Int k, int depth) {
    k %= mod;
    Int s = k*(k+1)/2%mod;
    if (depth == 1) return s;
    if (depth == 2) return (k*(k+1)%mod*(2*k+1)%mod*1171412551-k)%mod;
    return (s*s-2*s)%mod;
}

Int solve() {
    Int bounds[5] = {limit, limit};
    for (int d = 2; d <= 3; ++d) bounds[d] = cutoff(bounds[d-1], d);
    Int root = 1;
    while (Wide(root+1)*(root+1)*(root+1)*(root+1) <= limit) ++root;
    bounds[4] = root+2;
    Int total = 0;
    for (int k = 3; k <= bounds[4]; ++k) {
        std::set<Int> seen{1};
        visit(k, {k-1}, Int(k)*(k-1), seen);
        for (Int x : seen) total = (total+x)%mod;
    }
    for (int d = 1; d <= 3; ++d)
        total = (total+prefix(bounds[d],d)-prefix(bounds[d+1],d))%mod;
    return (total+mod)%mod;
}

int main() {
    std::cout << solve() << '\n';
}
