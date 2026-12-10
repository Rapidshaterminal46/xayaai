// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
const Migrations = artifacts.require("Migrations");

module.exports = function(deployer) {
  deployer.deploy(Migrations);
};
