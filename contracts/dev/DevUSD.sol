// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";

/// @title Worthless stand-in for a dollar-pegged token
/// @notice For local networks and tests only. Not backed by anything. A real
/// deployment passes the address of an existing stablecoin instead.
contract DevUSD is ERC20, Ownable {
    constructor(address owner) ERC20("Development USD (no value)", "devUSD") Ownable(owner) {}

    function decimals() public pure override returns (uint8) {
        return 6;
    }

    function mint(address to, uint256 amount) external onlyOwner {
        _mint(to, amount);
    }
}
