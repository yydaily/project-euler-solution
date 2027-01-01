#include <iostream>
#include <algorithm>
#include <vector>
int solve(int n) {
    int digits[] = {6,2,5,5,4,5,6,3,7,6};
    std::vector<unsigned char> product(n+1);
    for (int i = 1; i <= n; ++i)
        product[i] = product[i/10] + digits[i%10];
    for (int i = 2; i <= n/2; ++i)
        for (int j = 2; j <= i && j <= n/i; ++j)
            product[i*j] = std::min<int>(product[i*j], product[i]+product[j]+2);

    int largest = 0;
    for (int c : product) largest = std::max(largest, c);
    std::vector<std::vector<int>> groups(largest+1);
    int total = 0;
    for (int i = 1; i <= n; ++i) {
        int value = product[i];
        for (int c = 2; 2*c+2 < value; ++c)
            for (int a : groups[c])
                value = std::min(value, c+2+product[i-a]);
        if (value == product[i] && 2*value+2 < largest)
            groups[value].push_back(i);
        product[i] = value;
        total += value;
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
